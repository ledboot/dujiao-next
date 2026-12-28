import type { AdminOrder, AdminOrderItem, AdminOrderProcurementItem } from '@/api/types'

// 订单详情的利润口径。退款只记录在订单层，这里把退款分摊到订单项：
// - 若订单项关联上游采购单（procurement_orders），成本冲回按上游真实退款金额（折算本地币种）计算，与「采购单管理」一致；
// - 若为非上游商品，则按「退款冲回成本」开关决定是否同比例冲回成本，口径与后台仪表盘一致
//   （internal/modules/dashboard/infrastructure/gormstore/profit.go）。

// toNumber 把金额字段（字符串或数字）安全转成数值，空值与非法值算 0。
// 订单详情弹窗也用它解析金额，避免两处各写一份。
export const toNumber = (value?: string | number | null) => {
  if (value === null || value === undefined || value === '') return 0
  const parsed = Number(value)
  return Number.isNaN(parsed) ? 0 : parsed
}

const toCents = (amount: number) => Math.round(amount * 100)
const fromCents = (cents: number) => Number((cents / 100).toFixed(2))

export const itemRevenueAmount = (item: AdminOrderItem) =>
  toNumber(item.total_price) - toNumber(item.coupon_discount_amount)

export const itemCostAmount = (item: AdminOrderItem) =>
  toNumber(item.cost_price) * (item.quantity || 1)

// 按权重把 totalCents 分给各项，最后一个有权重的项吃掉尾差；权重全为 0 时平均分。
const distributeCents = (totalCents: number, weights: number[]) => {
  const shares = weights.map(() => 0)
  if (totalCents <= 0 || weights.length === 0) return shares
  const totalWeight = weights.reduce((sum, value) => sum + value, 0)
  if (totalWeight <= 0) {
    const base = Math.floor(totalCents / weights.length)
    let remainder = totalCents - base * weights.length
    return shares.map(() => {
      const extra = remainder > 0 ? 1 : 0
      if (remainder > 0) remainder -= 1
      return base + extra
    })
  }
  // 尾差不能给权重为 0 的项（例如已退满的订单项），否则它分到的退款会超过实付。
  const remainderIndex = weights.reduce((last, weight, index) => (weight > 0 ? index : last), -1)
  let assigned = 0
  return shares.map((_, index) => {
    if (index === remainderIndex) return Math.max(totalCents - assigned, 0)
    const share = Math.floor((totalCents * (weights[index] ?? 0)) / totalWeight)
    assigned += share
    return share
  })
}

const weightsOf = (items: AdminOrderItem[]) => items.map((item) => Math.max(itemRevenueAmount(item), 0))

/**
 * 把订单已退款金额分摊到订单项，返回 item.id -> 分摊金额。
 *
 * 父订单退款只记在父订单上，子订单的 refunded_amount 不会跟着变；
 * 直接退子订单则两边都会累加。所以先把子订单自己的退款精确分给其订单项，
 * 剩余的（父订单层）退款再按实付金额权重分给全部订单项。
 */
export const buildItemRefundAllocation = (order: AdminOrder | null | undefined) => {
  const allocation = new Map<number, number>()
  if (!order) return allocation

  const children = (order.children || []).filter((child) => child.items && child.items.length > 0)
  const groups: { items: AdminOrderItem[]; ownRefundCents: number }[] =
    children.length > 0
      ? children.map((child) => ({ items: child.items || [], ownRefundCents: toCents(Math.max(toNumber(child.refunded_amount), 0)) }))
      : [{ items: order.items || [], ownRefundCents: 0 }]
  const allItems = groups.flatMap((group) => group.items)
  if (allItems.length === 0) return allocation

  const refundedCents = toCents(Math.max(toNumber(order.refunded_amount), 0))
  if (refundedCents <= 0) return allocation

  const cents = new Map<number, number>()
  const add = (item: AdminOrderItem, value: number) => cents.set(item.id, (cents.get(item.id) || 0) + value)

  let ownTotal = 0
  if (children.length > 0) {
    groups.forEach((group) => {
      ownTotal += group.ownRefundCents
      distributeCents(group.ownRefundCents, weightsOf(group.items)).forEach((value, index) => add(group.items[index]!, value))
    })
  }
  // 第二步的权重是「实付 - 已分到的退款」：先退过子订单再退父订单时，
  // 同一笔钱不能再按原始实付分一次，否则该订单项分到的退款会超过实付。
  const remainingWeights = allItems.map((item) => Math.max(toCents(itemRevenueAmount(item)) - (cents.get(item.id) || 0), 0))
  distributeCents(Math.max(refundedCents - ownTotal, 0), remainingWeights).forEach((value, index) => add(allItems[index]!, value))

  cents.forEach((value, id) => allocation.set(id, fromCents(value)))
  return allocation
}

/**
 * 父订单层的退款比例 = 父订单层退款 / 父订单层还能退的金额，两边都先减掉各子订单自己已退之和。
 * 直接退子订单时父订单的 refunded_amount 也会累加，所以只退了子订单时这里为 0；
 * 分母同样要减，否则先退子订单、再退完父订单时比例到不了 100%。
 */
const parentLevelRefundRatio = (order: AdminOrder | null | undefined) => {
  const children = order?.children || []
  const ownTotal = children.reduce((sum, child) => sum + Math.max(toNumber(child.refunded_amount), 0), 0)
  const refundable = toNumber(order?.total_amount) - ownTotal
  return refundable > 0 ? Math.max(toNumber(order?.refunded_amount) - ownTotal, 0) / refundable : 0
}

export interface ItemUpstreamRefundAllocation {
  amounts: Map<number, number>
  procurementItemIds: Set<number>
}

export const procurementUpstreamRefundInLocal = (proc: AdminOrderProcurementItem | null | undefined) => {
  if (!proc) return 0
  const rawAmount = Math.max(toNumber(proc.upstream_refunded_amount), 0)
  if (rawAmount <= 0) return 0
  const rawRate = toNumber(proc.connection_exchange_rate)
  const rate = rawRate > 0 ? rawRate : 1
  return fromCents(toCents(rawAmount * rate))
}

/**
 * 把关联采购单的上游已退金额（折算本地币种）按成本权重分摊到对应订单项。
 * 同时记录哪些订单项属于上游采购履约：这类订单项的成本冲回以真实上游退款为准，
 * 不再受「按本地退款比例估算冲回成本」开关影响。
 */
export const buildItemUpstreamRefundAllocation = (
  order: AdminOrder | null | undefined,
): ItemUpstreamRefundAllocation => {
  const amounts = new Map<number, number>()
  const procurementItemIds = new Set<number>()
  const procurements = order?.procurement_orders || []
  if (!order || procurements.length === 0) {
    return { amounts, procurementItemIds }
  }

  const itemsByLocalOrderId = new Map<number, AdminOrderItem[]>()
  const pushItem = (localOrderId: number | undefined, item: AdminOrderItem) => {
    if (!localOrderId) return
    const list = itemsByLocalOrderId.get(localOrderId) || []
    if (!list.some((existing) => existing.id === item.id)) {
      list.push(item)
      itemsByLocalOrderId.set(localOrderId, list)
    }
  }

  const children = (order.children || []).filter((child) => child.items && child.items.length > 0)
  if (children.length > 0) {
    children.forEach((child) => {
      ;(child.items || []).forEach((item) => pushItem(child.id || item.order_id, item))
    })
  } else {
    ;(order.items || []).forEach((item) => pushItem(item.order_id || order.id, item))
  }

  const cents = new Map<number, number>()
  procurements.forEach((proc) => {
    const groupItems = itemsByLocalOrderId.get(proc.local_order_id) || []
    if (groupItems.length === 0) return
    groupItems.forEach((item) => procurementItemIds.add(item.id))

    const refundCents = toCents(procurementUpstreamRefundInLocal(proc))
    if (refundCents <= 0) return
    const costWeights = groupItems.map((item) => Math.max(itemCostAmount(item), 0))
    distributeCents(refundCents, costWeights).forEach((share, idx) => {
      const target = groupItems[idx]!
      cents.set(target.id, (cents.get(target.id) || 0) + share)
    })
  })

  cents.forEach((value, id) => amounts.set(id, fromCents(value)))
  return { amounts, procurementItemIds }
}

/**
 * 订单项利润 = 实付 - 成本 - 退款分摊 + 冲回成本。
 * - 若该项关联上游采购单：冲回成本取真实上游退款（折算本地币种），与采购单列表口径一致；
 * - 否则仅在 reversesCost 开启时生效，比例为该项被退款的占比（全额退款即冲回全部成本）。
 */
export const calcItemProfit = (
  order: AdminOrder | null | undefined,
  item: AdminOrderItem,
  allocation: Map<number, number>,
  reversesCost: boolean,
  upstreamAllocation?: ItemUpstreamRefundAllocation,
) => {
  const revenue = itemRevenueAmount(item)
  const cost = itemCostAmount(item)
  const refund = allocation.get(item.id) || 0
  const resolvedUpstream = upstreamAllocation ?? buildItemUpstreamRefundAllocation(order)
  let reversed = 0
  if (resolvedUpstream.procurementItemIds.has(item.id)) {
    reversed = resolvedUpstream.amounts.get(item.id) || 0
  } else if (reversesCost && cost !== 0 && (refund > 0 || revenue <= 0)) {
    // 实付为 0 的订单项（例如被定向优惠券抵成 0）分不到退款，
    // 但它整单退款时同样要冲回成本，否则利润永远比仪表盘少一块。
    let ratio: number
    if (revenue > 0) {
      ratio = refund / revenue
    } else {
      // 实付为 0 的订单项没有可比金额，按父订单层退款比例冲回，与后端一致。
      // 只看父订单层的退款：单独退了别的子订单不会让它跟着冲回成本。
      ratio = parentLevelRefundRatio(order)
    }
    reversed = cost * Math.min(Math.max(ratio, 0), 1)
  }
  return Number((revenue - cost - refund + reversed).toFixed(2))
}

export const hasManualCostOverride = (order: AdminOrder | null | undefined): boolean => {
  if (!order) return false
  const raw = order.manual_cost_override
  if (raw === null || raw === undefined) return false
  if (typeof raw === 'string' && raw.trim() === '') return false
  const parsed = Number(raw)
  return Number.isFinite(parsed) && parsed >= 0
}

/**
 * 整单利润。若设置了人工净成本覆写（manual_cost_override），
 * 直接以「商品实付总额 - 本地退款 - 人工净成本 - 商家承担手续费」计算，
 * 不再叠加上游退款或按比例冲回成本，与仪表盘口径一致。
 */
export const calcOrderProfit = (
  order: AdminOrder | null | undefined,
  paymentFee = 0,
): number => {
  if (!order) return 0
  if (hasManualCostOverride(order)) {
    const grossRevenue = order.items?.length
      ? order.items.reduce((sum, item) => sum + itemRevenueAmount(item), 0)
      : toNumber(order.total_amount)
    const netRevenue = grossRevenue - Math.max(toNumber(order.refunded_amount), 0)
    return Number((netRevenue - toNumber(order.manual_cost_override) - paymentFee).toFixed(2))
  }
  if (!order.items?.length) return 0
  const refundAllocation = buildItemRefundAllocation(order)
  const upstreamAllocation = buildItemUpstreamRefundAllocation(order)
  const itemTotal = order.items.reduce(
    (sum, item) => sum + calcItemProfit(order, item, refundAllocation, order.refund_reverses_cost === true, upstreamAllocation),
    0,
  )
  return Number((itemTotal - paymentFee).toFixed(2))
}
