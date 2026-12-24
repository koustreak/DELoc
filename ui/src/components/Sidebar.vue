<template>
  <aside class="w-40 bg-[#d2dce8] dark:bg-[#11141b] text-slate-700 dark:text-slate-300 flex flex-col border-r border-[#b8c6d8] dark:border-[#212633] flex-shrink-0 transition-colors duration-300">
    <nav class="flex-1 py-3 px-2 overflow-y-auto">
      <ul class="space-y-1">
        <li v-for="item in menuItems" :key="item.name">
          <a
            href="#"
            @click.prevent="$emit('change-tab', item.name)"
            :class="[
              'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all',
              activeTab === item.name 
                ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25' 
                : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
            ]"
          >
            <component :is="item.icon" :class="['w-4 h-4', activeTab === item.name ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500']" />
            <span>{{ item.name }}</span>
          </a>
        </li>
      </ul>
    </nav>

    <!-- Pinned Bottom: Config Center -->
    <div class="p-2 border-t border-[#b8c6d8] dark:border-[#212633] flex-shrink-0">
      <a
        href="#"
        @click.prevent="$emit('change-tab', 'ConfigCenter')"
        :class="[
          'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all',
          activeTab === 'ConfigCenter'
            ? 'bg-[#0b1f3a] dark:bg-[#1e2636] text-white font-semibold shadow-sm dark:ring-1 dark:ring-sky-400/25'
            : 'text-slate-700 dark:text-slate-400 font-medium hover:bg-[#c2cfe0]/80 dark:hover:bg-[#1a1f2b] hover:text-[#0b1f3a] dark:hover:text-slate-100'
        ]"
      >
        <SlidersHorizontal :class="['w-4 h-4', activeTab === 'ConfigCenter' ? 'text-sky-300 dark:text-sky-400' : 'text-slate-600 dark:text-slate-500']" />
        <span>Config Center</span>
      </a>
    </div>
  </aside>
</template>

<script setup>
import { ref } from 'vue'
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
</script>
