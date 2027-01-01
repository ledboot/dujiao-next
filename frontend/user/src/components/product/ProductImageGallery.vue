<template>
  <div class="space-y-3">
    <!-- Main Image (4:3, object-contain so text-bearing artwork is never cropped) -->
    <div
      class="relative overflow-hidden rounded-lg border border-border bg-card shadow-[var(--ui-shadow-1)]"
      @touchstart.passive="onImageTouchStart"
      @touchend.passive="onImageTouchEnd"
    >
      <Transition name="gallery-fade" mode="out-in">
        <div
          v-if="currentImage && !imageErrored"
          :key="currentImage"
          class="aspect-[4/3] w-full bg-secondary theme-img-edge"
        >
          <img
            :src="currentImage"
            :alt="productTitle"
            loading="eager"
            decoding="async"
            class="h-full w-full object-contain"
            @error="imageErrored = true"
          />
        </div>
        <div
          v-else
          key="gallery-fallback"
          class="flex aspect-[4/3] w-full items-center justify-center bg-secondary text-muted-foreground"
          role="img"
          :aria-label="productTitle"
        >
          <ImageIcon class="size-14 md:size-16" :stroke-width="1.5" aria-hidden="true" />
        </div>
      </Transition>
    </div>

    <!-- Thumbnail Strip: horizontal scroll on mobile, wrap on desktop -->
    <div
      v-if="images.length > 1"
      class="flex gap-2 overflow-x-auto pb-1 snap-x snap-mandatory md:flex-wrap md:overflow-visible md:pb-0"
    >
      <button
        v-for="(image, index) in images"
        :key="`${image}-${index}`"
        type="button"
        class="h-[52px] w-[52px] shrink-0 snap-start overflow-hidden rounded-sm border-2 bg-secondary transition-[border-color,opacity] duration-[var(--ui-duration-fast)] ease-out [-webkit-tap-highlight-color:transparent] md:h-16 md:w-16"
        :class="currentImage === image
          ? 'border-leaf opacity-100'
          : 'border-border opacity-80 hover:border-hairline-strong hover:opacity-100'"
        :aria-label="t('classic.imageAt', { n: index + 1 })"
        :aria-current="currentImage === image ? 'true' : undefined"
        @click="$emit('update:currentImage', image)"
      >
        <img
          v-if="!thumbErrors[index]"
          :src="image"
          alt=""
          loading="lazy"
          decoding="async"
          class="h-full w-full object-contain"
          @error="markThumbError(index)"
        />
        <span
          v-else
          class="flex h-full w-full items-center justify-center text-muted-foreground"
          aria-hidden="true"
        >
          <ImageIcon class="size-5" :stroke-width="1.5" />
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Image as ImageIcon } from 'lucide-vue-next'

const props = defineProps<{
  images: string[]
  currentImage: string
  productTitle: string
}>()

const emit = defineEmits<{
  'update:currentImage': [value: string]
}>()

const { t } = useI18n()

const imageErrored = ref(false)
const thumbErrors = ref<Record<number, boolean>>({})

watch(() => props.currentImage, () => {
  imageErrored.value = false
})

watch(() => props.images, () => {
  thumbErrors.value = {}
})

const markThumbError = (index: number) => {
  thumbErrors.value = { ...thumbErrors.value, [index]: true }
}

// Image touch swipe
let touchStartX = 0
const onImageTouchStart = (e: TouchEvent) => {
  touchStartX = e.touches[0]?.clientX ?? 0
}
const onImageTouchEnd = (e: TouchEvent) => {
  const touchEndX = e.changedTouches[0]?.clientX ?? 0
  const diff = touchStartX - touchEndX
  if (Math.abs(diff) < 50) return
  if (props.images.length <= 1) return
  const currentIdx = props.images.indexOf(props.currentImage)
  if (currentIdx === -1) return
  if (diff > 0) {
    emit('update:currentImage', props.images[(currentIdx + 1) % props.images.length] ?? '')
  } else {
    emit('update:currentImage', props.images[(currentIdx - 1 + props.images.length) % props.images.length] ?? '')
  }
}
</script>

<style scoped>
.gallery-fade-enter-active,
.gallery-fade-leave-active {
  transition: opacity var(--ui-duration-normal, 160ms) var(--ui-ease-out, cubic-bezier(0.16, 1, 0.3, 1));
}
.gallery-fade-enter-from,
.gallery-fade-leave-to {
  opacity: 0;
}
</style>
