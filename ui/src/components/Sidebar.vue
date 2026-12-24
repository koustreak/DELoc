<template>
  <aside
    @click="toggleSidebar"
    :style="{ width: isCollapsed ? '52px' : '160px' }"
    :title="isCollapsed ? 'Click empty space to expand sidebar (Ctrl+B)' : 'Click empty space to collapse sidebar (Ctrl+B)'"
    class="bg-[#d2dce8] dark:bg-[#11141b] text-slate-700 dark:text-slate-300 flex flex-col overflow-hidden flex-shrink-0 border-r border-[#b8c6d8] dark:border-[#212633] transition-[width,background-color] duration-200 ease-out select-none cursor-pointer"
  >
    <nav class="flex-1 py-3 px-1.5 overflow-y-auto overflow-x-hidden">
      <ul class="space-y-1">
        <li v-for="item in menuItems" :key="item.name">
          <a
            href="#"
            @click.prevent.stop="$emit('change-tab', item.name)"
            :title="item.name"
            :class="[
              'flex items-center rounded-md transition-all whitespace-nowrap cursor-pointer',
              isCollapsed ? 'justify-center px-0 py-2.5' : 'gap-2.5 px-3 py-2 text-xs',
              activeTab === item.name
                ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25'
                : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
            ]"
          >
            <component
              :is="item.icon"
              :class="[
                isCollapsed ? 'w-[18px] h-[18px]' : 'w-4 h-4',
                'shrink-0',
                activeTab === item.name ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500'
              ]"
            />
            <span v-if="!isCollapsed" class="truncate">{{ item.name }}</span>
          </a>
        </li>
      </ul>
    </nav>

    <!-- Pinned Bottom: Configs -->
    <div class="p-1.5 border-t border-[#b8c6d8] dark:border-[#212633] flex-shrink-0">
      <a
        href="#"
        @click.prevent.stop="$emit('change-tab', 'ConfigCenter')"
        title="Configs"
        :class="[
          'flex items-center rounded-md transition-all whitespace-nowrap cursor-pointer',
          isCollapsed ? 'justify-center px-0 py-2.5' : 'gap-2.5 px-3 py-2 text-xs',
          activeTab === 'ConfigCenter'
            ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25'
            : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
        ]"
      >
        <SlidersHorizontal
          :class="[
            isCollapsed ? 'w-[18px] h-[18px]' : 'w-4 h-4',
            'shrink-0',
            activeTab === 'ConfigCenter' ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500'
          ]"
        />
        <span v-if="!isCollapsed" class="truncate">Configs</span>
      </a>
    </div>
  </aside>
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
  SlidersHorizontal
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

const isCollapsed = ref(false)

function toggleSidebar() {
  isCollapsed.value = !isCollapsed.value
  try {
    localStorage.setItem('deloc_sidebar_collapsed', isCollapsed.value ? '1' : '0')
  } catch {
    // ignore storage errors
  }
}

function handleKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'b') {
    e.preventDefault()
    toggleSidebar()
  }
}

onMounted(() => {
  try {
    if (localStorage.getItem('deloc_sidebar_collapsed') === '1') {
      isCollapsed.value = true
    }
  } catch {
    // ignore
  }
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>
