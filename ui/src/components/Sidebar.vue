<template>
  <aside class="w-40 bg-[#1e222a] dark:bg-[#14171d] text-slate-300 flex flex-col border-r border-[#2d323d] dark:border-slate-800 flex-shrink-0 transition-colors duration-300">
    <nav class="flex-1 py-3 px-2 overflow-y-auto">
      <ul class="space-y-1">
        <li v-for="item in menuItems" :key="item.name">
          <a
            href="#"
            @click.prevent="$emit('change-tab', item.name)"
            :class="[
              'flex items-center gap-2.5 px-3 py-2 text-xs rounded-md transition-all border-l-[3px]',
              activeTab === item.name 
                ? 'bg-white/[0.09] text-white font-semibold border-blue-500 shadow-sm' 
                : 'border-transparent text-slate-300/90 font-medium hover:bg-white/[0.05] hover:text-white'
            ]"
          >
            <component :is="item.icon" :class="['w-4 h-4', activeTab === item.name ? 'text-blue-400' : 'text-slate-400']" />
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
