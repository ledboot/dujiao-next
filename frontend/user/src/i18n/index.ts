import { createI18n } from 'vue-i18n'
// 默认语言（兜底语言）静态打包；前台已固定为简体中文
import zhCN from './locales/zh-CN.json'

const DEFAULT_LOCALE = 'zh-CN'

export function detectLocale(): string {
    try {
        if (typeof localStorage !== 'undefined') {
            localStorage.removeItem('locale')
        }
    } catch {
        // 忽略存储不可用场景
    }
    return DEFAULT_LOCALE
}

const i18n = createI18n({
    legacy: false,
    locale: DEFAULT_LOCALE,
    fallbackLocale: DEFAULT_LOCALE,
    // 键断言为 string，避免 locale 类型被收窄为 "zh-CN" 字面量
    messages: { [DEFAULT_LOCALE]: zhCN } as Record<string, typeof zhCN>,
})

// 保持导出签名兼容；前台已固定为简体中文
export async function setI18nLocale(_locale: string): Promise<void> {
    i18n.global.locale.value = DEFAULT_LOCALE
}

// 保持导出签名兼容；不再预取其它语言包
export function warmupLocaleMessages(): void {
    // no-op
}

export default i18n
