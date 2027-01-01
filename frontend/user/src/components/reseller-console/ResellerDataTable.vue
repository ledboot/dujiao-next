<template>
  <div class="overflow-hidden rounded-lg border border-border bg-card shadow-[var(--ui-shadow-1)]">
    <Table>
      <slot />
    </Table>
  </div>
</template>

<script setup lang="ts">
import { Table } from '@/components/ui/table'
</script>
