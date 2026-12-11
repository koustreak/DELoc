<template>
  <aside class="w-48 bg-[#111827] dark:bg-[#070b14] text-slate-400 flex flex-col border-r border-slate-800/90 flex-shrink-0 transition-colors duration-300">
    <nav class="flex-1 py-3 space-y-0.5 overflow-y-auto">
      <ul class="space-y-0.5">
        <li v-for="item in menuItems" :key="item.name">
          <a
            href="#"
            @click.prevent="$emit('change-tab', item.name)"
            :class="[
              'flex items-center gap-2.5 px-4 py-2 text-xs font-medium transition-colors border-l-3',
              activeTab === item.name 
                ? 'bg-sky-500/12 text-white border-sky-400' 
                : 'border-transparent text-slate-400 hover:bg-slate-800/70 hover:text-slate-100'
            ]"
          >
            <component :is="item.icon" :class="['w-4 h-4', activeTab === item.name ? 'text-sky-400' : 'opacity-75']" />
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
