<script setup lang="ts">
import { APP_VERSION } from '../types'
import type { RecentFile } from '../types'

defineProps<{ files: RecentFile[]; activeId: string; busy: boolean }>()
defineEmits<{ create: []; pick: []; open: [file: RecentFile]; remove: [id: string]; context: [file: RecentFile, event: MouseEvent]; settings: [] }>()

function parentFolder(path: string) {
  const parts = path.replace(/\\/g, '/').split('/')
  return parts.slice(0, -1).slice(-2).join(' / ')
}
</script>

<template>
  <aside id="file-sidebar" class="file-sidebar" aria-label="文件列表">
    <div class="sidebar-actions" role="group" aria-label="文件操作">
      <button class="open-button new-button" title="新建 Markdown 文件 · Ctrl+N" :disabled="busy" @click="$emit('create')"><span aria-hidden="true">＋</span><span>新建</span></button>
      <button class="open-button" title="打开 Markdown 文件 · Ctrl+O" :disabled="busy" @click="$emit('pick')"><span class="folder-icon" aria-hidden="true" /><span>打开</span></button>
    </div>
    <h2 class="sidebar-heading">文件列表</h2>
    <p v-if="!files.length" class="sidebar-empty">打开过的文件会显示在这里</p>
    <nav v-else class="sidebar-navigation" aria-label="打开过的文件">
      <ul class="sidebar-files">
        <li v-for="file in files" :key="file.id" class="sidebar-row" :class="{ current: file.id === activeId }" @contextmenu.prevent="$emit('context', file, $event)">
          <button class="sidebar-file" :title="file.path" :aria-current="file.id === activeId ? 'page' : undefined" :disabled="busy" @click="$emit('open', file)">
            <svg v-if="file.pinned" class="sidebar-pin-icon" viewBox="0 0 24 24" aria-hidden="true"><path d="M16 9V4h1c.55 0 1-.45 1-1s-.45-1-1-1H7c-.55 0-1 .45-1 1s.45 1 1 1h1v5c0 1.66-1.34 3-3 3v2h5.97v7l1 1 1-1v-7H19v-2c-1.66 0-3-1.34-3-3z" fill="currentColor" /></svg>
            <span v-else class="sidebar-document-icon" aria-hidden="true" />
            <span class="sidebar-file-text">
              <span class="sidebar-file-title"><span class="sidebar-file-name">{{ file.name }}</span><span v-if="file.pinned" class="sidebar-pin-badge">置顶</span></span>
              <span class="sidebar-directory">{{ parentFolder(file.path) }}</span>
            </span>
          </button>
          <button class="sidebar-remove" :aria-label="`移除记录 ${file.name}`" title="移除记录" :disabled="busy" @click="$emit('remove', file.id)">×</button>
        </li>
      </ul>
    </nav>
    <footer class="sidebar-footer">
      <span>墨页 {{ APP_VERSION }}</span>
      <button class="sidebar-settings" aria-label="设置" title="设置" @click="$emit('settings')">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z" /></svg>
      </button>
    </footer>
  </aside>
</template>
