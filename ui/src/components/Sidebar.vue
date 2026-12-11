<template>
  <aside class="w-48 bg-[#f8fafc] dark:bg-[#111827] text-slate-600 dark:text-slate-400 flex flex-col border-r border-slate-200 dark:border-slate-800 flex-shrink-0 transition-colors duration-300">
    <nav class="flex-1 py-3 px-2.5 overflow-y-auto">
      <ul class="space-y-1">
        <li v-for="item in menuItems" :key="item.name">
          <a
            href="#"
            @click.prevent="$emit('change-tab', item.name)"
            :class="[
              'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all',
              activeTab === item.name 
                ? 'bg-blue-50 text-blue-700 font-semibold border border-blue-200/80 shadow-[0_1px_2px_rgba(37,99,235,0.06)]' 
                : 'border border-transparent text-slate-600 font-medium hover:bg-slate-200/60 hover:text-slate-900'
            ]"
          >
            <component :is="item.icon" :class="['w-4 h-4', activeTab === item.name ? 'text-blue-600' : 'text-slate-400']" />
            <span>{{ item.name }}</span>
          </a>
        </li>
      </ul>
    </nav>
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
  BookOpen 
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
