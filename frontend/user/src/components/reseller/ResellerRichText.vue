<template>
  <div class="overflow-hidden rounded-md border border-input bg-card shadow-[var(--ui-shadow-1)]">
    <div v-if="editor" class="flex flex-wrap items-center gap-1 border-b border-border bg-secondary p-2">
      <button type="button" :class="btnClass(editor.isActive('bold'))" :aria-pressed="editor.isActive('bold')" :aria-label="t('personalCenter.reseller.siteConfig.editor.bold')" :title="t('personalCenter.reseller.siteConfig.editor.bold')" @click="editor.chain().focus().toggleBold().run()">
        <Bold class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('italic'))" :aria-pressed="editor.isActive('italic')" :aria-label="t('personalCenter.reseller.siteConfig.editor.italic')" :title="t('personalCenter.reseller.siteConfig.editor.italic')" @click="editor.chain().focus().toggleItalic().run()">
        <Italic class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('underline'))" :aria-pressed="editor.isActive('underline')" :aria-label="t('personalCenter.reseller.siteConfig.editor.underline')" :title="t('personalCenter.reseller.siteConfig.editor.underline')" @click="editor.chain().focus().toggleUnderline().run()">
        <UnderlineIcon class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('strike'))" :aria-pressed="editor.isActive('strike')" :aria-label="t('personalCenter.reseller.siteConfig.editor.strike')" :title="t('personalCenter.reseller.siteConfig.editor.strike')" @click="editor.chain().focus().toggleStrike().run()">
        <Strikethrough class="h-4 w-4" aria-hidden="true" />
      </button>

      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true"></span>

      <button type="button" :class="btnClass(editor.isActive('heading', { level: 2 }))" :aria-pressed="editor.isActive('heading', { level: 2 })" :aria-label="t('personalCenter.reseller.siteConfig.editor.heading2')" :title="t('personalCenter.reseller.siteConfig.editor.heading2')" @click="editor.chain().focus().toggleHeading({ level: 2 }).run()">
        <Heading2 class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('heading', { level: 3 }))" :aria-pressed="editor.isActive('heading', { level: 3 })" :aria-label="t('personalCenter.reseller.siteConfig.editor.heading3')" :title="t('personalCenter.reseller.siteConfig.editor.heading3')" @click="editor.chain().focus().toggleHeading({ level: 3 }).run()">
        <Heading3 class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('bulletList'))" :aria-pressed="editor.isActive('bulletList')" :aria-label="t('personalCenter.reseller.siteConfig.editor.bulletList')" :title="t('personalCenter.reseller.siteConfig.editor.bulletList')" @click="editor.chain().focus().toggleBulletList().run()">
        <List class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('orderedList'))" :aria-pressed="editor.isActive('orderedList')" :aria-label="t('personalCenter.reseller.siteConfig.editor.orderedList')" :title="t('personalCenter.reseller.siteConfig.editor.orderedList')" @click="editor.chain().focus().toggleOrderedList().run()">
        <ListOrdered class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive('blockquote'))" :aria-pressed="editor.isActive('blockquote')" :aria-label="t('personalCenter.reseller.siteConfig.editor.blockquote')" :title="t('personalCenter.reseller.siteConfig.editor.blockquote')" @click="editor.chain().focus().toggleBlockquote().run()">
        <Quote class="h-4 w-4" aria-hidden="true" />
      </button>

      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true"></span>

      <button type="button" :class="btnClass(editor.isActive('link'))" :aria-pressed="editor.isActive('link')" :aria-label="t('personalCenter.reseller.siteConfig.editor.link')" :title="t('personalCenter.reseller.siteConfig.editor.link')" @click="addLink">
        <Link2 class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(false)" :aria-label="t('personalCenter.reseller.siteConfig.editor.image')" :title="t('personalCenter.reseller.siteConfig.editor.image')" :disabled="uploading" @click="triggerUpload">
        <Loader2 v-if="uploading" class="h-4 w-4 animate-spin" aria-hidden="true" />
        <ImagePlus v-else class="h-4 w-4" aria-hidden="true" />
      </button>

      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true"></span>

      <button type="button" :class="btnClass(editor.isActive({ textAlign: 'left' }))" :aria-pressed="editor.isActive({ textAlign: 'left' })" :aria-label="t('personalCenter.reseller.siteConfig.editor.alignLeft')" :title="t('personalCenter.reseller.siteConfig.editor.alignLeft')" @click="editor.chain().focus().setTextAlign('left').run()">
        <AlignLeft class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive({ textAlign: 'center' }))" :aria-pressed="editor.isActive({ textAlign: 'center' })" :aria-label="t('personalCenter.reseller.siteConfig.editor.alignCenter')" :title="t('personalCenter.reseller.siteConfig.editor.alignCenter')" @click="editor.chain().focus().setTextAlign('center').run()">
        <AlignCenter class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(editor.isActive({ textAlign: 'right' }))" :aria-pressed="editor.isActive({ textAlign: 'right' })" :aria-label="t('personalCenter.reseller.siteConfig.editor.alignRight')" :title="t('personalCenter.reseller.siteConfig.editor.alignRight')" @click="editor.chain().focus().setTextAlign('right').run()">
        <AlignRight class="h-4 w-4" aria-hidden="true" />
      </button>

      <span class="mx-1 h-5 w-px bg-border" aria-hidden="true"></span>

      <button type="button" :class="btnClass(false)" :aria-label="t('personalCenter.reseller.siteConfig.editor.undo')" :title="t('personalCenter.reseller.siteConfig.editor.undo')" :disabled="!editor.can().undo()" @click="editor.chain().focus().undo().run()">
        <Undo2 class="h-4 w-4" aria-hidden="true" />
      </button>
      <button type="button" :class="btnClass(false)" :aria-label="t('personalCenter.reseller.siteConfig.editor.redo')" :title="t('personalCenter.reseller.siteConfig.editor.redo')" :disabled="!editor.can().redo()" @click="editor.chain().focus().redo().run()">
        <Redo2 class="h-4 w-4" aria-hidden="true" />
      </button>
    </div>

    <EditorContent :editor="editor" />

    <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFileChange" />
    <p v-if="uploadError" role="alert" class="border-t border-danger/30 bg-danger-soft px-3 py-2 text-xs font-medium text-danger">{{ uploadError }}</p>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { EditorContent, useEditor } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Image from '@tiptap/extension-image'
import Link from '@tiptap/extension-link'
import Placeholder from '@tiptap/extension-placeholder'
import TextAlign from '@tiptap/extension-text-align'
import Underline from '@tiptap/extension-underline'
import {
    AlignCenter,
    AlignLeft,
    AlignRight,
    Bold,
    Heading2,
    Heading3,
    ImagePlus,
    Italic,
    Link2,
    List,
    ListOrdered,
    Loader2,
    Quote,
    Redo2,
    Strikethrough,
    Underline as UnderlineIcon,
    Undo2,
} from 'lucide-vue-next'
import { resellerAPI } from '../../api'
import { getImageUrl } from '../../utils/image'
import { processHtmlForDisplay, processHtmlForStorage } from '../../utils/content'

const props = defineProps<{ modelValue: string; placeholder?: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const { t } = useI18n()
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const uploadError = ref('')

const btnClass = (active: boolean) =>
    [
        'inline-flex h-11 w-11 items-center justify-center rounded-sm border text-ink-secondary transition-[background-color,border-color,color] duration-[var(--ui-duration-fast)] hover:bg-card hover:text-foreground disabled:cursor-not-allowed disabled:bg-muted disabled:text-muted-foreground',
        active ? 'border-leaf bg-primary-soft text-leaf' : 'border-transparent',
    ].join(' ')

const editor = useEditor({
    content: processHtmlForDisplay(props.modelValue),
    extensions: [
        StarterKit,
        Underline,
        Link.configure({ openOnClick: false, HTMLAttributes: { class: 'text-leaf underline decoration-1 underline-offset-[3px]' } }),
        Image.configure({ HTMLAttributes: { class: 'max-w-full h-auto rounded-md' }, allowBase64: false }),
        Placeholder.configure({
            placeholder: () => props.placeholder || t('personalCenter.reseller.siteConfig.editor.placeholder'),
        }),
        TextAlign.configure({ types: ['heading', 'paragraph'] }),
    ],
    editorProps: {
        attributes: {
            class: 'theme-prose prose prose-sm dark:prose-invert max-w-none focus:outline-none min-h-[180px] px-4 py-3 text-foreground',
        },
    },
    onUpdate: ({ editor }) => {
        emit('update:modelValue', editor.isEmpty ? '' : processHtmlForStorage(editor.getHTML()))
    },
})

watch(
    () => props.modelValue,
    (value) => {
        if (!editor.value) return
        const displayValue = processHtmlForDisplay(value || '')
        if (editor.value.getHTML() !== displayValue) {
            editor.value.commands.setContent(displayValue, false)
        }
    },
)

const addLink = () => {
    if (!editor.value) return
    const previous = (editor.value.getAttributes('link').href as string) || ''
    const url = window.prompt(t('personalCenter.reseller.siteConfig.editor.linkPrompt'), previous)
    if (url === null) return
    if (url === '') {
        editor.value.chain().focus().extendMarkRange('link').unsetLink().run()
        return
    }
    editor.value.chain().focus().extendMarkRange('link').setLink({ href: url }).run()
}

const triggerUpload = () => fileInput.value?.click()

const onFileChange = async (e: Event) => {
    const input = e.target as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    uploading.value = true
    uploadError.value = ''
    try {
        const res = await resellerAPI.uploadImage(file)
        const url = res.data?.data?.url
        if (url && editor.value) {
            editor.value.chain().focus().setImage({ src: getImageUrl(url) }).run()
        }
    } catch (err: any) {
        uploadError.value = err?.message || t('personalCenter.reseller.siteConfig.uploadFailed')
    } finally {
        uploading.value = false
    }
}

onBeforeUnmount(() => editor.value?.destroy())
</script>

<style scoped>
@reference "../../style.css";

:deep(.ProseMirror) {
    outline: none;
}

:deep(.ProseMirror p.is-editor-empty:first-child::before) {
    @apply pointer-events-none float-left h-0 text-muted-foreground;
    content: attr(data-placeholder);
}

:deep(.ProseMirror img) {
    max-width: 100%;
    height: auto;
    border-radius: 0.5rem;
}

:deep(.ProseMirror a) {
    @apply text-leaf underline decoration-1 underline-offset-[3px];
}
</style>
