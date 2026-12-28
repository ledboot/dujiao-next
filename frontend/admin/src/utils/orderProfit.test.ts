import { describe, expect, it } from 'vitest'
import type { AdminOrder, AdminOrderItem } from '@/api/types'
import { buildItemRefundAllocation, calcItemProfit, calcOrderProfit, hasManualCostOverride } from './orderProfit'

const makeItem = (id: number, total: number, cost: number, quantity = 1): AdminOrderItem =>
  ({ id, total_price: total, cost_price: cost, quantity, coupon_discount_amount: 0 }) as unknown as AdminOrderItem

const makeOrder = (patch: Partial<AdminOrder>): AdminOrder => ({ id: 1, total_amount: 0, refunded_amount: 0, ...patch }) as unknown as AdminOrder

const profitOf = (order: AdminOrder, item: AdminOrderItem, reversesCost: boolean) =>
  calcItemProfit(order, item, buildItemRefundAllocation(order), reversesCost)

// 每个订单都是「父订单 + 子订单」，父订单的 items 由子订单聚合而来（id 相同）。
const familyOf = (children: AdminOrder[], patch: Partial<AdminOrder>) => {
  const items = children.flatMap((child) => child.items || [])
  return makeOrder({ ...patch, items, children })
}

describe('订单详情利润', () => {
  it('issue #386：价格 50、成本 30、全额退款 50，开启冲回成本后利润为 0', () => {
    const item = makeItem(1, 50, 30)
    const child = makeOrder({ id: 2, total_amount: 50, refunded_amount: 0, items: [item] })
    const order = familyOf([child], { total_amount: 50, refunded_amount: 50 })
    expect(profitOf(order, item, true)).toBe(0)
  })

  it('关闭冲回成本时保持原口径：成本视为已发生，利润为 -30', () => {
    const item = makeItem(1, 50, 30)
    const child = makeOrder({ id: 2, total_amount: 50, items: [item] })
    const order = familyOf([child], { total_amount: 50, refunded_amount: 50 })
    expect(profitOf(order, item, false)).toBe(-30)
  })

  it('没有退款时两种口径一致', () => {
    const item = makeItem(1, 50, 30)
    const order = makeOrder({ total_amount: 50, items: [item] })
    expect(profitOf(order, item, true)).toBe(20)
    expect(profitOf(order, item, false)).toBe(20)
  })

  it('部分退款按比例冲回成本：退 20，利润 = 50-30-20+12 = 12', () => {
    const item = makeItem(1, 50, 30)
    const order = makeOrder({ total_amount: 50, refunded_amount: 20, items: [item] })
    expect(profitOf(order, item, true)).toBe(12)
    expect(profitOf(order, item, false)).toBe(0)
  })

  it('成本乘以数量：2 件、成本 15、实付 100，全额退款后利润为 0', () => {
    const item = makeItem(1, 100, 15, 2)
    const order = makeOrder({ total_amount: 100, refunded_amount: 100, items: [item] })
    expect(profitOf(order, item, true)).toBe(0)
  })

  it('实付为 0 的订单项整单退款时也要冲回成本', () => {
    // A：实付 50、成本 30；B：原价 10 被定向优惠券抵成 0、成本 6。
    // 整单退 50：仪表盘成本基数 36 全部冲回，利润 0；订单详情两边必须一致。
    const a = makeItem(1, 50, 30)
    const b = { ...makeItem(2, 10, 6), coupon_discount_amount: 10 } as unknown as AdminOrderItem
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 50, items: [a] }),
        makeOrder({ id: 12, total_amount: 0, items: [b] }),
      ],
      { total_amount: 50, refunded_amount: 50 },
    )
    // A 分到 50，利润 50-30-50+30 = 0
    expect(profitOf(order, a, true)).toBe(0)
    // B 实付 0 分不到退款，但同样要冲回成本：0-6-0+6 = 0
    expect(profitOf(order, b, true)).toBe(0)
    // 关闭冲回成本时 B 保持成本已发生
    expect(profitOf(order, b, false)).toBe(-6)
  })

  it('只退其他子订单时，实付为 0 的订单项不冲回成本', () => {
    // A 实付 60、成本 30；B 被优惠券抵成 0、成本 6。只直接退子订单 A 60（父订单总额 100）。
    // 这笔退款在仪表盘里只冲回 A 的成本，B 不应跟着冲回。
    const a = makeItem(1, 60, 30)
    const b = { ...makeItem(2, 10, 6), coupon_discount_amount: 10 } as unknown as AdminOrderItem
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 60, refunded_amount: 60, items: [a] }),
        makeOrder({ id: 12, total_amount: 0, refunded_amount: 0, items: [b] }),
      ],
      { total_amount: 100, refunded_amount: 60 },
    )
    expect(profitOf(order, a, true)).toBe(0)
    expect(profitOf(order, b, true)).toBe(-6)
  })

  it('实付为 0 且未退款时不冲回成本', () => {
    const b = { ...makeItem(2, 10, 6), coupon_discount_amount: 10 } as unknown as AdminOrderItem
    const order = makeOrder({ total_amount: 0, refunded_amount: 0, items: [b] })
    expect(profitOf(order, b, true)).toBe(-6)
  })
})

describe('父子订单退款分摊', () => {
  it('父订单退款不会写入子订单 refunded_amount，分摊按 item.id 覆盖子订单项', () => {
    const a = makeItem(1, 60, 30)
    const b = makeItem(2, 40, 10)
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 60, refunded_amount: 0, items: [a] }),
        makeOrder({ id: 12, total_amount: 40, refunded_amount: 0, items: [b] }),
      ],
      { total_amount: 100, refunded_amount: 100 },
    )
    const allocation = buildItemRefundAllocation(order)
    expect(allocation.get(1)).toBe(60)
    expect(allocation.get(2)).toBe(40)
    expect(profitOf(order, a, true)).toBe(0)
    expect(profitOf(order, b, true)).toBe(0)
    expect(profitOf(order, a, false)).toBe(-30)
  })

  it('直接退子订单：金额精确落到该子订单的订单项，不被其他子订单稀释', () => {
    const a = makeItem(1, 60, 30)
    const b = makeItem(2, 40, 10)
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 60, refunded_amount: 60, items: [a] }),
        makeOrder({ id: 12, total_amount: 40, refunded_amount: 0, items: [b] }),
      ],
      { total_amount: 100, refunded_amount: 60 },
    )
    const allocation = buildItemRefundAllocation(order)
    expect(allocation.get(1)).toBe(60)
    expect(allocation.get(2) || 0).toBe(0)
    expect(profitOf(order, a, true)).toBe(0)
    expect(profitOf(order, b, true)).toBe(30)
  })

  it('先退子订单再退父订单：父订单层退款不再按原始实付重复分摊', () => {
    // A 实付 60、成本 30；B 实付 40、成本 10。先直接退子订单 A 60，再退父订单剩下的 40。
    // 第一步 A 已分到 60，第二步若仍按原始实付 60/40 分配，A 会多拿 24；
    // 按「实付 - 已分到」加权后 A 权重 0、B 权重 40，正好各 60 / 40。
    const a = makeItem(1, 60, 30)
    const b = makeItem(2, 40, 10)
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 60, refunded_amount: 60, items: [a] }),
        makeOrder({ id: 12, total_amount: 40, refunded_amount: 0, items: [b] }),
      ],
      { total_amount: 100, refunded_amount: 100 },
    )
    const allocation = buildItemRefundAllocation(order)
    expect(allocation.get(1)).toBe(60)
    expect(allocation.get(2)).toBe(40)
    expect(profitOf(order, a, true)).toBe(0)
    expect(profitOf(order, b, true)).toBe(0)
  })

  it('先退子订单再退完父订单：实付为 0 的订单项成本全部冲回', () => {
    // A 实付 60、成本 30；B 实付 40、成本 10；Z 实付 0、成本 6。
    // 先退子订单 A 60，再退父订单剩下的 40，整单已全额退款，利润应为 0。
    const a = makeItem(1, 60, 30)
    const b = makeItem(2, 40, 10)
    const z = makeItem(3, 0, 6)
    const order = familyOf(
      [
        makeOrder({ id: 11, total_amount: 60, refunded_amount: 60, items: [a] }),
        makeOrder({ id: 12, total_amount: 40, refunded_amount: 0, items: [b] }),
        makeOrder({ id: 13, total_amount: 0, refunded_amount: 0, items: [z] }),
      ],
      { total_amount: 100, refunded_amount: 100 },
    )
    expect(profitOf(order, a, true)).toBe(0)
    expect(profitOf(order, b, true)).toBe(0)
    expect(profitOf(order, z, true)).toBe(0)
  })

  it('尾差不落到已退满的订单项上', () => {
    // 三个 10 元子订单 + 一个已退满 60 的末项，父订单再退 10：
    // 除不尽的 1 分钱给最后一个还没退满的项，末项保持 60。
    const items = [makeItem(1, 10, 5), makeItem(2, 10, 5), makeItem(3, 10, 5), makeItem(4, 60, 30)]
    const order = familyOf(
      items.map((item, index) =>
        makeOrder({ id: 10 + index, total_amount: Number(item.total_price), refunded_amount: index === 3 ? 60 : 0, items: [item] }),
      ),
      { total_amount: 90, refunded_amount: 70 },
    )
    const allocation = buildItemRefundAllocation(order)
    expect(allocation.get(4)).toBe(60)
    expect(allocation.get(3)).toBe(3.34)
    expect(profitOf(order, items[3]!, true)).toBe(0)
  })

  it('分摊总和等于已退款金额，尾差不丢失', () => {
    const items = [makeItem(1, 33.33, 10), makeItem(2, 33.33, 10), makeItem(3, 33.34, 10)]
    const order = familyOf(
      items.map((item, index) => makeOrder({ id: 10 + index, total_amount: Number(item.total_price), items: [item] })),
      { total_amount: 100, refunded_amount: 50 },
    )
    const total = [...buildItemRefundAllocation(order).values()].reduce((sum, value) => sum + value, 0)
    expect(Number(total.toFixed(2))).toBe(50)
  })

  it('没有退款时分摊为空', () => {
    const order = makeOrder({ total_amount: 50, items: [makeItem(1, 50, 30)] })
    expect(buildItemRefundAllocation(order).size).toBe(0)
  })
})

describe('关联上游采购单的真实退款利润口径', () => {
  it('即使未开启退款冲回成本开关，也按上游真实退款计入利润（370 - 280 - 296 + 224 = 18）', () => {
    const item1 = { ...makeItem(141, 370, 280), order_id: 280 }
    const item2 = { ...makeItem(142, 65, 56), order_id: 281 }
    const order = familyOf(
      [
        makeOrder({ id: 280, total_amount: 370, refunded_amount: 296, items: [item1] }),
        makeOrder({ id: 281, total_amount: 65, refunded_amount: 0, items: [item2] }),
      ],
      {
        id: 279,
        total_amount: 435,
        refunded_amount: 296,
        procurement_orders: [
          {
            id: 33,
            connection_id: 1,
            connection_exchange_rate: '1',
            local_order_id: 280,
            local_order_no: 'DJ-01',
            status: 'partially_refunded',
            upstream_amount: '280.00',
            upstream_refunded_amount: '224.00',
          },
          {
            id: 34,
            connection_id: 1,
            connection_exchange_rate: '1',
            local_order_id: 281,
            local_order_no: 'DJ-02',
            status: 'fulfilled',
            upstream_amount: '56.00',
          },
        ],
      },
    )
    expect(profitOf(order, item1, false)).toBe(18)
    expect(profitOf(order, item2, false)).toBe(9)
    expect(profitOf(order, item1, true)).toBe(18)
    expect(profitOf(order, item2, true)).toBe(9)
  })

  it('上游未退款时，即使开启退款冲回成本开关也不虚增上游冲回（370 - 280 - 296 + 0 = -206）', () => {
    const item1 = { ...makeItem(141, 370, 280), order_id: 280 }
    const order = familyOf(
      [makeOrder({ id: 280, total_amount: 370, refunded_amount: 296, items: [item1] })],
      {
        id: 279,
        total_amount: 370,
        refunded_amount: 296,
        procurement_orders: [
          {
            id: 33,
            connection_id: 1,
            connection_exchange_rate: '1',
            local_order_id: 280,
            local_order_no: 'DJ-01',
            status: 'fulfilled',
            upstream_amount: '280.00',
          },
        ],
      },
    )
    expect(profitOf(order, item1, true)).toBe(-206)
    expect(profitOf(order, item1, false)).toBe(-206)
  })

  it('跨币种上游退款按连接汇率折算本地币种（36 USD * 7.2 = 259.20 CNY）', () => {
    const item = { ...makeItem(1, 400, 324), order_id: 10 }
    const order = makeOrder({
      id: 10,
      total_amount: 400,
      refunded_amount: 320,
      items: [item],
      procurement_orders: [
        {
          id: 91,
          connection_id: 3,
          connection_exchange_rate: '7.2',
          local_order_id: 10,
          local_order_no: 'DJ-10',
          status: 'partially_refunded',
          upstream_amount: '45.00',
          upstream_currency: 'USD',
          upstream_refunded_amount: '36.00',
        },
      ],
    })
    // 400 - 324 - 320 + 259.2 = 15.2
    expect(profitOf(order, item, false)).toBe(15.2)
  })
})

describe('人工净成本覆写（manual_cost_override）口径', () => {
  it('#334 场景：实付 370、退 70、人工净成本 235，忽略上游退款 280，利润为 65', () => {
    const item = { ...makeItem(169, 370, 280), order_id: 335 }
    const order = makeOrder({
      id: 334,
      total_amount: 370,
      refunded_amount: 70,
      manual_cost_override: '235.00',
      refund_reverses_cost: true,
      items: [item],
      procurement_orders: [
        {
          id: 57,
          connection_id: 1,
          connection_exchange_rate: '1',
          local_order_id: 335,
          local_order_no: 'DJ-335',
          status: 'refunded',
          upstream_amount: '280.00',
          upstream_refunded_amount: '280.00',
        },
      ],
    })
    expect(hasManualCostOverride(order)).toBe(true)
    expect(calcOrderProfit(order, 0)).toBe(65)
    expect(calcOrderProfit(order, 5.55)).toBe(59.45)
  })

  it('支持 0.00 覆写，null 或空字符串回退自动计算', () => {
    const item = makeItem(1, 100, 60)
    const zeroOrder = makeOrder({ total_amount: 100, refunded_amount: 20, manual_cost_override: '0.00', items: [item] })
    expect(hasManualCostOverride(zeroOrder)).toBe(true)
    expect(calcOrderProfit(zeroOrder, 0)).toBe(80)

    const nullOrder = makeOrder({ total_amount: 100, refunded_amount: 0, manual_cost_override: null, items: [item] })
    expect(hasManualCostOverride(nullOrder)).toBe(false)
    expect(calcOrderProfit(nullOrder, 0)).toBe(40)

    const emptyOrder = makeOrder({ total_amount: 100, refunded_amount: 0, manual_cost_override: '   ', items: [item] })
    expect(hasManualCostOverride(emptyOrder)).toBe(false)
    expect(calcOrderProfit(emptyOrder, 0)).toBe(40)
  })
})
