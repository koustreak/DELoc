<template>
  <div class="h-screen w-screen flex flex-col bg-slate-50 dark:bg-[#15171e] overflow-hidden font-sans transition-colors duration-300">
    <!-- OS Custom Title Bar -->
    <TitleBar class="flex-shrink-0" @open-config-center="openConfigCenter()" />

    <!-- Application Body -->
    <div class="flex-1 flex overflow-hidden">
      <!-- Left Navigation Menu -->
      <Sidebar :active-tab="currentTab" @change-tab="handleTabChange" />
      
      <main class="flex-1 overflow-hidden">
        <Dashboard v-if="currentTab === 'Dashboard'" />
        <Services v-else-if="currentTab === 'Services'" @open-config="openConfigCenter" />
        <Stacks v-else-if="currentTab === 'Stacks'" />
        <Volumes v-else-if="currentTab === 'Volumes'" />
        <Plugins v-else-if="currentTab === 'Plugins'" />
        <Notebooks v-else-if="currentTab === 'Notebooks'" />
        <ConfigCenter
          v-else-if="currentTab === 'ConfigCenter'"
          :initial-file="configTargetFile"
          :initial-expand-key="configTargetCard"
        />
      </main>
    </div>

    <!-- Advertisement & Status Footer -->
    <footer class="h-[24px] flex-shrink-0 bg-[#1e3a5f] border-t border-[#2b4f7d] text-slate-100 flex items-center justify-between px-3 text-[10.5px] font-medium tracking-wide z-50">
      <div class="flex items-center gap-4">
        <div class="flex items-center gap-1.5 hover:text-white transition-colors cursor-default"><Activity class="w-[11px] h-[11px] text-emerald-400" /> Mode: Local</div>
        <div class="flex items-center gap-1.5 hover:text-white transition-colors cursor-default"><Tag class="w-[11px] h-[11px] text-sky-300" /> v1.0.0</div>
        <div class="flex items-center gap-1.5 text-slate-200/90"><User class="w-[11px] h-[11px] text-sky-200/70" /> Developer: Koushik (Aka Bhootnath)</div>
      </div>
      
      <div class="flex items-center gap-3.5">
        <a href="https://www.linkedin.com/in/koushik-dutta-9797a8209" target="_blank" class="flex items-center gap-1 text-slate-100 hover:text-sky-300 hover:underline transition-all">
          <Linkedin class="w-[11px] h-[11px] text-sky-300" /> LinkedIn
        </a>
        <a href="https://github.com/koustreak/DELoc" target="_blank" class="flex items-center gap-1.5 bg-white/10 hover:bg-white/20 border border-white/15 px-2 py-0.5 rounded transition-all cursor-pointer">
          <Star class="w-3 h-3 text-amber-300 fill-amber-300" /> <span class="tracking-tight text-white">( hit me a star ) GitHub</span>
        </a>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { Activity, Tag, User, Star, Linkedin } from 'lucide-vue-next'
import TitleBar from './components/TitleBar.vue'
import Sidebar from './components/Sidebar.vue'
import Dashboard from './components/Dashboard.vue'
import Services from './components/Services.vue'
import Stacks from './components/Stacks.vue'
import Volumes from './components/Volumes.vue'
import Plugins from './components/Plugins.vue'
import Notebooks from './components/Notebooks.vue'
import ConfigCenter from './components/ConfigCenter.vue'

const currentTab = ref('Dashboard')
const configTargetFile = ref('services.json')
const configTargetCard = ref('')

function handleTabChange(tab) {
  if (tab === 'ConfigCenter') {
    configTargetCard.value = ''
  }
  currentTab.value = tab
}

function openConfigCenter(payload = {}) {
  configTargetFile.value = payload.file || 'services.json'
  configTargetCard.value = payload.expandKey || ''
  currentTab.value = 'ConfigCenter'
}
</script>

<style>
/* Dark Mode Global Overrides */
html.dark .bg-white { background-color: #1a1d24 !important; }
html.dark .bg-slate-50, html.dark .bg-slate-100 { background-color: #14171d !important; }
html.dark .bg-\[\#f8fafc\], html.dark .bg-\[\#fbfcfd\] { background-color: #14171d !important; border-color: #2a2e36 !important; }
html.dark .bg-\[\#f2f5f9\] { background-color: #0f1115 !important; }
html.dark .border-slate-100, html.dark .border-slate-200, html.dark .border-slate-300 { border-color: #2a2e36 !important; }
html.dark .text-slate-800, html.dark .text-slate-700 { color: #f1f5f9 !important; }
html.dark .text-slate-600, html.dark .text-slate-500 { color: #94a3b8 !important; }
html.dark .text-slate-400 { color: #64748b !important; }
html.dark .divide-slate-100 > :not([hidden]) ~ :not([hidden]) { border-color: #2a2e36 !important; }
html.dark .hover\:bg-slate-50:hover, html.dark .hover\:bg-slate-100:hover { background-color: #2a2e36 !important; }
html.dark input, html.dark select { background-color: #0f1115 !important; color: #f1f5f9 !important; border-color: #2a2e36 !important; }

html, body {
  margin: 0;
  padding: 0;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
  background-color: transparent;
}
body {
  font-family: 'Inter', 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
}
</style>
