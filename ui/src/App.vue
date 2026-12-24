<template>
  <div class="h-screen w-screen flex flex-col bg-slate-50 dark:bg-[#15171e] overflow-hidden font-sans transition-colors duration-300">
    <!-- OS Custom Title Bar -->
    <TitleBar class="flex-shrink-0" />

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
    <footer class="h-[24px] flex-shrink-0 bg-[#1e3a5f] dark:bg-[#0e1117] border-t border-[#2b4f7d] dark:border-[#1f2533] text-slate-100 dark:text-slate-300 flex items-center justify-between px-3 text-[10.5px] font-medium tracking-wide z-50 transition-colors duration-300">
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
/* ── Enterprise Eye-Soothing Obsidian Black Dark Theme ── */
html.dark {
  color-scheme: dark;
}

/* Layer 0: App Canvas & Page Backgrounds */
html.dark .bg-\[\#f2f5f9\],
html.dark .bg-\[\#f4f6fa\],
html.dark .bg-slate-50\/50,
html.dark .bg-slate-50\/20,
html.dark .bg-slate-50\/30,
html.dark .bg-slate-50\/40 {
  background-color: #0b0d11 !important;
}

/* Layer 1: Recessed Panels, Sub-Headers & Secondary Surfaces */
html.dark .bg-slate-50,
html.dark .bg-slate-50\/60,
html.dark .bg-slate-50\/70,
html.dark .bg-slate-50\/80,
html.dark .bg-slate-50\/90,
html.dark .bg-slate-100,
html.dark .bg-slate-100\/80 {
  background-color: #11141b !important;
}

/* Layer 2: Elevated Cards, Modals, Headers & Popovers */
html.dark .bg-white,
html.dark .bg-\[\#f8fafc\],
html.dark .bg-\[\#fbfcfd\] {
  background-color: #161a23 !important;
  border-color: #242a38 !important;
}

/* Remove glaring white inset highlights on service cards in dark mode */
html.dark .group {
  box-shadow: 0 4px 12px -2px rgba(0, 0, 0, 0.45) !important;
}

/* Borders & Dividers */
html.dark .border-slate-100,
html.dark .border-slate-200,
html.dark .border-slate-200\/60,
html.dark .border-slate-200\/70,
html.dark .border-slate-200\/80,
html.dark .border-slate-200\/90,
html.dark .border-slate-300,
html.dark .border-slate-300\/80,
html.dark .border-slate-300\/90 {
  border-color: #242a38 !important;
}
html.dark .divide-slate-100 > :not([hidden]) ~ :not([hidden]),
html.dark .divide-slate-200 > :not([hidden]) ~ :not([hidden]),
html.dark .divide-slate-200\/70 > :not([hidden]) ~ :not([hidden]) {
  border-color: #202634 !important;
}

/* Eye-Soothing Typography (Soft Off-White, No Glare) */
html.dark .text-slate-900,
html.dark .text-slate-800,
html.dark .text-\[\#0b1f3a\] {
  color: #e6edf3 !important;
}
html.dark .text-slate-700 {
  color: #cfd8e3 !important;
}
html.dark .text-slate-600 {
  color: #9ba7b8 !important;
}
html.dark .text-slate-500 {
  color: #8290a4 !important;
}
html.dark .text-slate-400 {
  color: #657387 !important;
}
html.dark .border-\[\#0b1f3a\] {
  border-color: #58a6ff !important;
}

/* Hover States */
html.dark .hover\:bg-slate-50:hover,
html.dark .hover\:bg-slate-50\/50:hover,
html.dark .hover\:bg-slate-50\/60:hover,
html.dark .hover\:bg-slate-50\/70:hover,
html.dark .hover\:bg-slate-50\/80:hover,
html.dark .hover\:bg-slate-100:hover,
html.dark .hover\:bg-slate-200\/70:hover {
  background-color: #1e2432 !important;
}
html.dark .hover\:text-slate-800:hover,
html.dark .hover\:text-slate-900:hover {
  color: #f0f6fc !important;
}

/* Inputs, Selects & Code Blocks */
html.dark input:not([type="checkbox"]):not([type="radio"]):not([type="range"]),
html.dark select {
  background-color: #0e1117 !important;
  color: #e6edf3 !important;
  border-color: #283040 !important;
}
html.dark input:focus,
html.dark select:focus {
  border-color: #3b82f6 !important;
}
html.dark code {
  background-color: #1c2230 !important;
  color: #93c5fd !important;
}

/* Soothing Translucent Semantic Badges & Banners (No Blinding Pastels) */
html.dark .bg-blue-50,
html.dark .bg-blue-50\/60,
html.dark .bg-blue-50\/70,
html.dark .bg-blue-50\/50,
html.dark .bg-blue-50\/20 {
  background-color: rgba(56, 139, 253, 0.12) !important;
}
html.dark .border-blue-100,
html.dark .border-blue-200,
html.dark .border-blue-200\/50,
html.dark .border-blue-200\/70,
html.dark .border-blue-200\/80 {
  border-color: rgba(56, 139, 253, 0.28) !important;
}
html.dark .text-blue-600,
html.dark .text-blue-700,
html.dark .text-blue-800,
html.dark .text-blue-900 {
  color: #79c0ff !important;
}

html.dark .bg-emerald-50,
html.dark .bg-emerald-50\/70 {
  background-color: rgba(46, 160, 67, 0.13) !important;
}
html.dark .border-emerald-200,
html.dark .border-emerald-300 {
  border-color: rgba(46, 160, 67, 0.3) !important;
}
html.dark .text-emerald-700,
html.dark .text-emerald-800 {
  color: #56d364 !important;
}

html.dark .bg-amber-50,
html.dark .bg-amber-50\/70,
html.dark .bg-amber-50\/90 {
  background-color: rgba(210, 153, 34, 0.13) !important;
}
html.dark .border-amber-200,
html.dark .border-amber-200\/80,
html.dark .border-amber-300\/80,
html.dark .border-amber-300\/90 {
  border-color: rgba(210, 153, 34, 0.3) !important;
}
html.dark .text-amber-700,
html.dark .text-amber-800 {
  color: #e3b341 !important;
}

html.dark .bg-rose-50,
html.dark .bg-rose-50\/60,
html.dark .bg-rose-50\/70,
html.dark .bg-red-50 {
  background-color: rgba(248, 81, 73, 0.13) !important;
}
html.dark .border-rose-100,
html.dark .border-rose-200,
html.dark .border-rose-200\/80,
html.dark .border-red-200 {
  border-color: rgba(248, 81, 73, 0.3) !important;
}
html.dark .text-rose-600,
html.dark .text-rose-700,
html.dark .text-rose-800,
html.dark .text-red-700 {
  color: #ff7b72 !important;
}

/* Subtle Dark Scrollbars */
html.dark ::-webkit-scrollbar {
  width: 7px;
  height: 7px;
}
html.dark ::-webkit-scrollbar-track {
  background: #0b0d11;
}
html.dark ::-webkit-scrollbar-thumb {
  background: #283040;
  border-radius: 4px;
}
html.dark ::-webkit-scrollbar-thumb:hover {
  background: #3a455a;
}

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
