<template>
  <div class="relative flex flex-shrink-0 h-full select-none">
    <!-- Main Collapsible & Resizable Sidebar -->
    <aside
      :style="{ width: isCollapsed ? '0px' : `${sidebarWidth}px` }"
      :class="[
        'bg-[#d2dce8] dark:bg-[#11141b] text-slate-700 dark:text-slate-300 flex flex-col overflow-hidden flex-shrink-0',
        isCollapsed ? 'border-r-0' : 'border-r border-[#b8c6d8] dark:border-[#212633]',
        isDragging ? 'transition-none' : 'transition-[width] duration-150 ease-out'
      ]"
    >
      <nav class="flex-1 py-3 px-2 overflow-y-auto overflow-x-hidden">
        <ul class="space-y-1">
          <li v-for="item in menuItems" :key="item.name">
            <a
              href="#"
              @click.prevent="$emit('change-tab', item.name)"
              :title="item.name"
              :class="[
                'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all whitespace-nowrap',
                activeTab === item.name
                  ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25'
                  : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
              ]"
            >
              <component :is="item.icon" :class="['w-4 h-4 shrink-0', activeTab === item.name ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500']" />
              <span class="truncate">{{ item.name }}</span>
            </a>
          </li>
        </ul>
      </nav>

      <!-- Pinned Bottom: Config Center -->
      <div class="p-2 border-t border-[#b8c6d8] dark:border-[#212633] flex-shrink-0">
        <a
          href="#"
          @click.prevent="$emit('change-tab', 'ConfigCenter')"
          title="Config Center"
          :class="[
            'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all whitespace-nowrap',
            activeTab === 'ConfigCenter'
              ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25'
              : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
          ]"
        >
          <SlidersHorizontal :class="['w-4 h-4 shrink-0', activeTab === 'ConfigCenter' ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500']" />
          <span class="truncate">Config Center</span>
        </a>
      </div>
    </aside>

    <!-- VS Code Style Interactive Drag Sash (Works both expanded & collapsed) -->
    <div
      @mousedown.prevent="startDrag"
      @dblclick="resetWidth"
      :class="[
        'absolute top-0 bottom-0 z-30 cursor-col-resize group flex items-center justify-center transition-colors',
        isCollapsed ? 'left-0 w-2' : '-right-[3px] w-[6px]'
      ]"
      :title="isCollapsed ? 'Drag right or click button to expand sidebar (Ctrl+B)' : 'Drag to resize, drag left to collapse, double-click to reset (Ctrl+B)'"
    >
      <!-- Highlight line on hover / active drag (VS Code Blue Sash) -->
      <div
        :class="[
          'h-full w-[2px] transition-colors duration-150',
          isDragging ? 'bg-blue-500' : 'bg-transparent group-hover:bg-blue-500/75'
        ]"
      ></div>
    </div>

    <!-- Floating Re-Open Pill when Fully Collapsed -->
    <button
      v-if="isCollapsed"
      type="button"
      @click="expandSidebar"
      class="absolute top-2.5 left-0 z-40 w-5 h-9 rounded-r-md bg-[#0b1f3a] dark:bg-[#1e2636] hover:bg-blue-600 text-sky-300 hover:text-white border border-l-0 border-slate-600/40 shadow-md flex items-center justify-center cursor-pointer transition-all hover:w-6"
      title="Expand Sidebar (Ctrl+B)"
    >
      <ChevronRight class="w-3.5 h-3.5" />
    </button>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import {
  Home,
  Layers,
  Database,
  HardDrive,
  Puzzle,
  BookOpen,
  SlidersHorizontal,
  ChevronRight
} from 'lucide-vue-next'

const props = defineProps({
  activeTab: {
    type: String,
    default: 'Dashboard'
  }
})

const emit = defineEmits(['change-tab'])

const menuItems = [
  { name: 'Dashboard', icon: Home },
  { name: 'Services', icon: Layers },
  { name: 'Stacks', icon: Database },
  { name: 'Volumes', icon: HardDrive },
  { name: 'Plugins', icon: Puzzle },
  { name: 'Notebooks', icon: BookOpen },
]

const DEFAULT_WIDTH = 164
const MIN_WIDTH = 124
const MAX_WIDTH = 260
const COLLAPSE_THRESHOLD = 76

const sidebarWidth = ref(DEFAULT_WIDTH)
const isCollapsed = ref(false)
const isDragging = ref(false)
let lastExpandedWidth = DEFAULT_WIDTH

function persistLayout() {
  try {
    localStorage.setItem('deloc_sidebar_width', String(sidebarWidth.value))
    localStorage.setItem('deloc_sidebar_collapsed', isCollapsed.value ? '1' : '0')
  } catch {
    // ignore storage errors
  }
}

function startDrag(e) {
  isDragging.value = true
  document.body.style.cursor = 'col-resize'
  window.addEventListener('mousemove', onDragMove)
  window.addEventListener('mouseup', stopDrag)
}

function onDragMove(e) {
  if (!isDragging.value) return
  const x = e.clientX

  if (x < COLLAPSE_THRESHOLD) {
    isCollapsed.value = true
  } else {
    isCollapsed.value = false
    const clamped = Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, x))
    sidebarWidth.value = clamped
    lastExpandedWidth = clamped
  }
}

function stopDrag() {
  if (!isDragging.value) return
  isDragging.value = false
  document.body.style.cursor = ''
  window.removeEventListener('mousemove', onDragMove)
  window.removeEventListener('mouseup', stopDrag)
  persistLayout()
}

function expandSidebar() {
  isCollapsed.value = false
  sidebarWidth.value = lastExpandedWidth || DEFAULT_WIDTH
  persistLayout()
}

function toggleSidebar() {
  if (isCollapsed.value) {
    expandSidebar()
  } else {
    lastExpandedWidth = sidebarWidth.value
    isCollapsed.value = true
    persistLayout()
  }
}

function resetWidth() {
  isCollapsed.value = false
  sidebarWidth.value = DEFAULT_WIDTH
  lastExpandedWidth = DEFAULT_WIDTH
  persistLayout()
}

function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'b') {
    e.preventDefault()
    toggleSidebar()
  }
}

onMounted(() => {
  try {
    const savedW = parseInt(localStorage.getItem('deloc_sidebar_width') || '', 10)
    if (!Number.isNaN(savedW) && savedW >= MIN_WIDTH && savedW <= MAX_WIDTH) {
      sidebarWidth.value = savedW
      lastExpandedWidth = savedW
    }
    if (localStorage.getItem('deloc_sidebar_collapsed') === '1') {
      isCollapsed.value = true
    }
  } catch {
    // ignore
  }
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  stopDrag()
  window.removeEventListener('keydown', handleKeydown)
})
</script>
