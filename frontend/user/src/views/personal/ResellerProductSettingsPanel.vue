<template>
  <Card
    class="yunyou-ticket-panel p-5 sm:p-6 classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-[var(--yy-block)_var(--yy-pad)] classic:sm:p-[var(--yy-block)_var(--yy-pad)] classic:shadow-[var(--yy-lift)]"
  >
    <Alert
      v-if="panelAlert"
      class="mb-5"
      :variant="pageAlertVariant(panelAlert.level)"
      :class="pageAlertToneClass(panelAlert.level)"
    >
      <AlertDescription>{{ panelAlert.message }}</AlertDescription>
    </Alert>

    <div
      class="mb-5 flex flex-col gap-3 md:flex-row md:items-center"
      :class="embedded ? 'md:justify-end' : 'md:justify-between classic:border-b classic:border-dashed classic:border-[var(--yy-rule)] classic:pb-3.5'"
    >
      <div v-if="!embedded" class="min-w-0">
        <h2 class="text-xl font-bold text-foreground classic:text-[18px] classic:leading-[25px] classic:md:text-[20px] classic:md:leading-[28px]">
          <span class="yunyou-kicker" data-heading>{{ t('personalCenter.reseller.productSettings.title') }}</span>
        </h2>
        <p class="mt-1 text-sm text-ink-secondary">{{ t('personalCenter.reseller.productSettings.subtitle') }}</p>
      </div>
      <Button type="button" variant="outline" size="sm" data-yy-action="soft" :disabled="loading" @click="loadRows(pagination.page)">
        {{ t('orders.filters.refresh') }}
      </Button>
    </div>

    <div class="mb-4 grid grid-cols-1 gap-3 md:grid-cols-[minmax(0,1fr)_auto]">
      <Input
        v-model.trim="filters.keyword"
        type="text"
        class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
        :placeholder="t('personalCenter.reseller.productSettings.searchPlaceholder')"
        @keyup.enter="searchRows"
      />
      <Button type="button" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" :disabled="loading" @click="searchRows">
        {{ t('orders.filters.search') }}
      </Button>
    </div>

    <div v-if="loading" class="space-y-3" aria-busy="true">
      <div v-for="idx in 3" :key="idx" aria-hidden="true" class="theme-skeleton h-20 rounded-md border border-border"></div>
    </div>

    <div v-else-if="rows.length === 0" class="rounded-md border border-dashed border-hairline-strong px-4 py-8 text-center text-sm text-ink-secondary classic:rounded-[10px] classic:border-[var(--yy-rule)]">
      {{ t('personalCenter.reseller.productSettings.empty') }}
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="row in rows"
        :id="`reseller-product-row-${row.product.id}`"
        :key="row.product.id"
        class="yunyou-ticket-panel rounded-lg border border-border bg-card p-4 shadow-[var(--ui-shadow-1)] classic:rounded-[14px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-panel)] classic:p-4 classic:shadow-[var(--yy-lift)]"
      >
        <div class="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <div class="font-bold text-foreground [overflow-wrap:anywhere]">{{ getProductTitle({ ...row.product.title, ...row.product_setting?.title }) }}</div>
              <Badge :variant="countListedSkus(row) > 0 ? 'success' : 'neutral'" size="xs">
                {{ countListedSkus(row) > 0 ? t('personalCenter.reseller.productSettings.displayed') : t('personalCenter.reseller.productSettings.hidden') }}
              </Badge>
            </div>
            <div class="mt-1 font-mono text-xs text-muted-foreground [overflow-wrap:anywhere]">#{{ row.product.id }} / {{ row.product.slug }}</div>
          </div>
          <Button
            type="button"
            size="sm"
            :disabled="detailLoading || saving || imageUploads > 0"
            @click="openEditor(row.product.id)"
          >
            {{ t('personalCenter.reseller.productSettings.edit') }}
          </Button>
        </div>
        <div class="mt-4 grid gap-3 border-t border-dashed border-[var(--yy-rule)] pt-4 sm:grid-cols-3">
          <div class="rounded-md border border-border bg-secondary/50 px-3 py-2.5 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.reseller.productSettings.basePrice') }}</div>
            <div class="mt-1 font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ row.product.base_price_amount ?? row.product.price_amount }}</div>
          </div>
          <div class="rounded-md border border-border bg-primary-soft px-3 py-2.5 classic:rounded-[10px] classic:border-[var(--yy-edge)] classic:bg-[var(--yy-mint)]">
            <div class="text-xs font-medium text-leaf">{{ t('personalCenter.reseller.productSettings.effectivePrice') }}</div>
            <div class="mt-1 font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ summarizeProductEffectivePrice(row) }}</div>
            <Alert v-if="summarizeProductEffectivePrice(row) === '-'" variant="destructive" class="mt-2"><AlertDescription>{{ t('personalCenter.reseller.productSettings.priceNotSetHint') }}</AlertDescription></Alert>
          </div>
          <div class="rounded-md border border-border bg-secondary/50 px-3 py-2.5 classic:rounded-[10px] classic:border-[var(--yy-edge)]">
            <div class="text-xs font-medium text-muted-foreground">{{ t('personalCenter.reseller.productSettings.listedSkuCount') }}</div>
            <div class="mt-1 font-mono text-sm font-bold tabular-nums whitespace-nowrap text-foreground">{{ countListedSkus(row) }} / {{ countActiveSkus(row) }}</div>
          </div>
        </div>

        <div
          v-if="editing?.product.id === row.product.id"
          data-testid="reseller-product-editor"
          class="mt-4 overflow-hidden rounded-[12px] border border-[var(--yy-edge)] bg-[var(--yy-panel)]"
        >
          <div class="yunyou-header-band flex flex-wrap items-center justify-between gap-3 border-b border-dashed border-[var(--yy-rule)] px-4 py-3.5">
            <div class="min-w-0">
              <h3 class="text-base font-bold text-foreground">
                <span class="yunyou-kicker" data-heading>{{ t('personalCenter.reseller.productSettings.editorTitle') }}</span>
              </h3>
              <div class="mt-1 flex flex-wrap items-center gap-2">
                <span class="text-xs text-ink-secondary [overflow-wrap:anywhere]">{{ getProductTitle(editing.product.title) }}</span>
                <Badge variant="accent" size="xs" class="font-mono tabular-nums">{{ t('personalCenter.reseller.productSettings.effectivePrice') }} {{ summarizeProductEffectivePrice(editing) }}</Badge>
              </div>
            </div>
            <Button type="button" variant="outline" size="sm" data-yy-action="soft" :disabled="saving || imageUploads > 0" @click="closeEditor">
              {{ t('common.cancel') }}
            </Button>
          </div>

          <div class="p-4">
            <div v-if="detailLoading" class="theme-skeleton h-24 rounded-md border border-border" aria-busy="true" aria-hidden="true"></div>
            <div v-else class="space-y-4">
              <fieldset class="space-y-3" :disabled="saving">
                <p class="text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.productSettings.customTitle') }}</p>
                <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.productSettings.titleHint') }}</p>
                <label v-for="lang in resellerLocales" :key="lang" class="block space-y-1.5">
                  <span class="text-xs font-medium text-ink-secondary">{{ t(`personalCenter.reseller.productSettings.titleLocales.${lang}`) }}</span>
                  <Input
                    v-model="productTitle[lang]"
                    :maxlength="200"
                    class="min-h-11 text-base sm:text-sm classic:min-h-[46px] classic:rounded-[9px] classic:text-[16px] classic:md:text-[14px]"
                    :placeholder="editing.product.title[lang] || getProductTitle(editing.product.title)"
                  />
                </label>
              </fieldset>
              <fieldset class="space-y-3 border-t border-dashed border-[var(--yy-rule)] pt-4" :disabled="saving || imageUploads > 0">
                <p class="text-sm font-semibold text-foreground">{{ t('personalCenter.reseller.productSettings.images') }}</p>
                <p class="text-xs text-muted-foreground">{{ t('personalCenter.reseller.productSettings.imagesHint') }}</p>
                <div class="rounded-[10px] border border-dashed border-[var(--yy-rule)] bg-card p-4 transition-colors duration-[var(--ui-duration-fast)] hover:border-leaf">
                  <div class="flex flex-wrap gap-3">
                    <ResellerImageField
                      v-for="(_, index) in productImages"
                      :key="index"
                      gallery
                      @uploading="trackImageUpload"
                      :model-value="productImages[index] || ''"
                      @update:model-value="value => productImages.splice(index, 1, ...(value ? [value] : []))"
                    />
                    <ResellerImageField v-if="productImages.length < 10" gallery model-value="" @uploading="trackImageUpload" @update:model-value="value => value && productImages.push(value)" />
                  </div>
                  <p class="mt-3 border-t border-dashed border-[var(--yy-rule)] pt-3 text-xs text-muted-foreground">{{ t('personalCenter.reseller.siteConfig.uploadHint') }}</p>
                </div>
              </fieldset>
              <div class="border-t border-dashed border-[var(--yy-rule)] pt-1">
                <ResellerProductRuleEditor
                  v-model="productForm"
                  :label="t('personalCenter.reseller.productSettings.productLevelRule')"
                  :base-price="editing.product.base_price_amount ?? editing.product.price_amount"
                  :effective-price="previewEffectiveFor(0, summarizeEffectivePrice(editing.product_setting))"
                  :invalid="previewInvalidFor(0)"
                  :error-code="previewErrorFor(0)"
                />
              </div>
              <div v-if="editing.skus.length > 0" class="space-y-3 border-t border-dashed border-[var(--yy-rule)] pt-4">
                <div v-for="sku in editing.skus" :key="sku.id" class="rounded-[10px] border border-[var(--yy-edge)] bg-card px-4">
                  <ResellerProductRuleEditor
                    :model-value="skuFormFor(sku.id)"
                    :label="buildSkuLabel(sku)"
                    :base-price="sku.base_price_amount"
                    :effective-price="previewEffectiveFor(sku.id, summarizeSkuEffectivePrice(sku))"
                    :invalid="previewInvalidFor(sku.id)"
                    :error-code="previewErrorFor(sku.id)"
                    @update:model-value="updateSkuForm(sku.id, $event)"
                  />
                </div>
              </div>
              <div class="flex flex-wrap gap-2.5 border-t border-dashed border-[var(--yy-rule)] pt-4">
                <Button type="button" class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]" :disabled="saving || imageUploads > 0" @click="saveEditing">
                  {{ saving ? t('personalCenter.reseller.productSettings.saving') : t('personalCenter.reseller.productSettings.save') }}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  data-yy-action="soft"
                  class="min-h-11 font-semibold classic:min-h-[46px] classic:rounded-[10px]"
                  :disabled="saving || imageUploads > 0"
                  @click="resetProductRule"
                >
                  {{ t('personalCenter.reseller.productSettings.resetProductRule') }}
                </Button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="!loading && pagination.total_page > 1" class="mt-5 flex flex-wrap items-center justify-center gap-3">
      <Button type="button" variant="outline" size="sm" data-yy-action="soft" :disabled="pagination.page <= 1" @click="goPage(pagination.page - 1)">
        {{ t('orders.prevPage') }}
      </Button>
      <span class="rounded-md border border-border bg-secondary px-4 py-2 font-mono text-sm tabular-nums text-ink-secondary classic:rounded-[9px] classic:border-[var(--yy-edge)]" aria-live="polite">
        {{ t('orders.pageInfo', { page: pagination.page, total: pagination.total_page }) }}
      </span>
      <Button type="button" variant="outline" size="sm" data-yy-action="soft" :disabled="pagination.page >= pagination.total_page" @click="goPage(pagination.page + 1)">
        {{ t('orders.nextPage') }}
      </Button>
    </div>

  </Card>
</template>

<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { resellerAPI } from '../../api/reseller'
import type {
  ResellerProductSettingData,
  ResellerProductSettingDetailData,
  ResellerProductSettingPayloadItem,
  ResellerProductSettingPreviewData,
  ResellerProductSettingProductData,
  ResellerProductSettingSKUData,
} from '../../api/types'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { pageAlertToneClass, pageAlertVariant, type PageAlert } from '../../utils/alerts'
import { getLocalizedText, normalizeLocalizedTextForForm, resellerLocales } from '../../utils/resellerSiteConfig'
import {
  buildResellerProductSettingPayload,
  countActiveSkus,
  countListedSkus,
  isResellerProductSettingDetail,
  normalizeResellerProductSettingsPagination,
  normalizeResellerProductSettingForm,
  summarizeEffectivePrice,
  summarizeProductEffectivePrice,
} from '../../utils/resellerProductSettings'
import { formatSkuSpecValues } from '../../utils/sku'
import ResellerImageField from '../../components/reseller/ResellerImageField.vue'
import ResellerProductRuleEditor from './ResellerProductRuleEditor.vue'

withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const { t, locale } = useI18n()

const loading = ref(false)
const detailLoading = ref(false)
const saving = ref(false)
const rows = ref<ResellerProductSettingDetailData[]>([])
const editing = ref<ResellerProductSettingDetailData | null>(null)
const panelAlert = ref<PageAlert | null>(null)
const productForm = ref<ResellerProductSettingPayloadItem>(normalizeResellerProductSettingForm({ sku_id: 0 }))
const productTitle = ref(normalizeLocalizedTextForForm())
const productImages = ref<string[]>([])
const imageUploads = ref(0)
const trackImageUpload = (active: boolean) => { imageUploads.value += active ? 1 : -1 }
const skuForms = reactive<Record<number, ResellerProductSettingPayloadItem>>({})
const pagination = reactive({ page: 1, page_size: 20, total: 0, total_page: 1 })

type PreviewEntry = { effective: string; valid: boolean; errorCode: string }
// key 0 = 商品级规则，其余为 sku_id。生效价随编辑实时由后端预览接口刷新，与保存/下单口径一致。
const previewByKey = reactive<Record<number, PreviewEntry>>({})
let previewTimer: ReturnType<typeof setTimeout> | null = null
let previewSeq = 0

const filters = reactive({
  keyword: '',
})

const unwrapData = <T,>(response: any): T | null => response?.data?.data || null

const clearSkuForms = () => {
  Object.keys(skuForms).forEach((key) => {
    delete skuForms[Number(key)]
  })
}

const formFromSetting = (
  setting: ResellerProductSettingData | undefined,
  skuID: number,
): ResellerProductSettingPayloadItem =>
  normalizeResellerProductSettingForm({
    sku_id: skuID,
    is_listed: setting?.is_listed,
    pricing_mode: setting?.pricing_mode,
    markup_percent: setting?.markup_percent,
    fixed_markup_amount: setting?.fixed_markup_amount,
    fixed_price_amount: setting?.fixed_price_amount,
    sort_order: setting?.sort_order,
  })

const clearPreview = () => {
  Object.keys(previewByKey).forEach((key) => delete previewByKey[Number(key)])
}

// 用已保存的生效价先行填充预览，避免打开编辑器瞬间出现空值，随后由实时预览刷新。
const seedPreviewFromDetail = (detail: ResellerProductSettingDetailData) => {
  clearPreview()
  if (detail.product_setting?.effective_price_amount) {
    previewByKey[0] = { effective: detail.product_setting.effective_price_amount, valid: true, errorCode: '' }
  }
  detail.skus.forEach((sku) => {
    const effective = sku.effective_price_amount || sku.setting?.effective_price_amount
    if (effective) previewByKey[sku.id] = { effective, valid: true, errorCode: '' }
  })
}

const applyDetailToEditor = (detail: ResellerProductSettingDetailData) => {
  productTitle.value = normalizeLocalizedTextForForm(detail.product_setting?.title)
  productImages.value = [...(detail.product_setting?.images || [])]
  productForm.value = formFromSetting(detail.product_setting, 0)
  clearSkuForms()
  detail.skus.forEach((sku) => {
    skuForms[sku.id] = formFromSetting(sku.setting, sku.id)
  })
  editing.value = detail
  seedPreviewFromDetail(detail)
  schedulePreview()
}

const runPreview = async () => {
  const current = editing.value
  if (!current) return
  const productID = current.product.id
  const seq = ++previewSeq
  try {
    const payload = buildResellerProductSettingPayload([
      productForm.value,
      ...current.skus.map((sku) => skuFormFor(sku.id)),
    ])
    const response = await resellerAPI.previewProductSettings(productID, payload)
    const data = unwrapData<ResellerProductSettingPreviewData>(response)
    // 丢弃过期结果（编辑器已切换商品或有更新的请求在途）。
    if (seq !== previewSeq || editing.value?.product.id !== productID) return
    const next: Record<number, PreviewEntry> = {}
    ;(data?.items || []).forEach((item) => {
      next[item.sku_id] = {
        effective: item.effective_price_amount,
        valid: item.valid,
        errorCode: item.error_code || '',
      }
    })
    clearPreview()
    Object.assign(previewByKey, next)
  } catch {
    // 预览失败静默：保留上次值；保存时后端仍会做权威校验。
  }
}

const schedulePreview = () => {
  if (previewTimer) clearTimeout(previewTimer)
  previewTimer = setTimeout(runPreview, 350)
}

const previewEffectiveFor = (key: number, fallback: string) => previewByKey[key]?.effective || fallback
const previewInvalidFor = (key: number) => previewByKey[key]?.valid === false
const previewErrorFor = (key: number) => previewByKey[key]?.errorCode || ''

watch(
  () => [productForm.value, skuForms],
  () => {
    if (editing.value) schedulePreview()
  },
  { deep: true },
)

const scrollProductRowIntoView = async (productID: number) => {
  await nextTick()
  const reduced = typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  document.getElementById(`reseller-product-row-${productID}`)?.scrollIntoView({
    behavior: reduced ? 'auto' : 'smooth',
    block: 'nearest',
  })
}

const skuFormFor = (skuID: number): ResellerProductSettingPayloadItem => {
  if (!skuForms[skuID]) {
    skuForms[skuID] = formFromSetting(undefined, skuID)
  }
  return skuForms[skuID]
}

const updateSkuForm = (skuID: number, value: ResellerProductSettingPayloadItem) => {
  skuForms[skuID] = value
}

const showAlert = (level: PageAlert['level'], message: string) => {
  panelAlert.value = { level, message }
}

const getProductTitle = (title: ResellerProductSettingProductData['title']) =>
  getLocalizedText(title, String(locale.value))

const loadRows = async (page = pagination.page) => {
  loading.value = true
  panelAlert.value = null
  try {
    const params: Record<string, string | number> = { page, page_size: pagination.page_size }
    if (filters.keyword.trim()) params.keyword = filters.keyword.trim()
    const response = await resellerAPI.productSettings(params)
    rows.value = unwrapData<ResellerProductSettingDetailData[]>(response) || []
    Object.assign(pagination, normalizeResellerProductSettingsPagination(response?.data?.pagination, pagination))
  } catch (err: any) {
    rows.value = []
    showAlert('error', err?.message || t('personalCenter.reseller.productSettings.loadFailed'))
  } finally {
    loading.value = false
  }
}

const searchRows = () => loadRows(1)
const goPage = (page: number) => loadRows(page)

const closeEditor = () => {
  if (previewTimer) {
    clearTimeout(previewTimer)
    previewTimer = null
  }
  previewSeq++
  clearPreview()
  editing.value = null
}

const openEditor = async (productID: number) => {
  detailLoading.value = true
  panelAlert.value = null
  const existing = rows.value.find((row) => row.product.id === productID)
  if (existing) {
    applyDetailToEditor(existing)
    await scrollProductRowIntoView(productID)
  }
  try {
    const response = await resellerAPI.productSettingDetail(productID)
    const detail = unwrapData<ResellerProductSettingDetailData>(response)
    if (detail) {
      applyDetailToEditor(detail)
      await scrollProductRowIntoView(productID)
    }
  } catch (err: any) {
    showAlert('error', err?.message || t('personalCenter.reseller.productSettings.loadFailed'))
  } finally {
    detailLoading.value = false
  }
}

const buildSkuLabel = (sku: ResellerProductSettingSKUData) => {
  const spec = formatSkuSpecValues(sku.spec_values, String(locale.value))
  const fallback = sku.sku_code || `#${sku.id}`
  return `${t('personalCenter.reseller.productSettings.skuLevelRule')} · ${spec || fallback}`
}

const summarizeSkuEffectivePrice = (sku: ResellerProductSettingSKUData) => {
  return String(sku.effective_price_amount || sku.setting?.effective_price_amount || '').trim() || '-'
}

const saveEditing = async () => {
  if (!editing.value) return
  saving.value = true
  panelAlert.value = null
  try {
    const payload = buildResellerProductSettingPayload([
      productForm.value,
      ...editing.value.skus.map((sku) => skuFormFor(sku.id)),
    ])
    const response = await resellerAPI.updateProductSettings(editing.value.product.id, {
      settings: payload.settings.map(item => item.sku_id === 0
        ? { ...item, title: { ...productTitle.value }, images: [...productImages.value] }
        : item),
    })
    const detail = unwrapData<ResellerProductSettingDetailData>(response)
    if (detail) {
      applyDetailToEditor(detail)
    }
    await loadRows(pagination.page)
    showAlert('success', t('personalCenter.reseller.productSettings.saveSuccess'))
  } catch (err: any) {
    showAlert('error', err?.message || t('personalCenter.reseller.productSettings.saveFailed'))
  } finally {
    saving.value = false
  }
}

const resetProductRule = async () => {
  if (!editing.value) return
  saving.value = true
  panelAlert.value = null
  try {
    const productID = editing.value.product.id
    const response = await resellerAPI.resetProductSetting(productID, 0)
    const detail = unwrapData<ResellerProductSettingDetailData>(response)
    if (isResellerProductSettingDetail(detail)) {
      applyDetailToEditor(detail)
    } else {
      await openEditor(productID)
    }
    await loadRows(pagination.page)
    showAlert('success', t('personalCenter.reseller.productSettings.resetSuccess'))
  } catch (err: any) {
    showAlert('error', err?.message || t('personalCenter.reseller.productSettings.resetFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(() => loadRows(1))

onUnmounted(() => {
  if (previewTimer) {
    clearTimeout(previewTimer)
    previewTimer = null
  }
})
</script>
