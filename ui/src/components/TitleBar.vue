<template>
  <div class="titlebar" :class="{ maximized: isMaximized }">
    <!-- Drag region -->
    <div class="titlebar-drag" @dblclick="toggleMaximise">
      <img src="/deloc-navbar-logo.png" alt="DELoc" class="titlebar-logo" />
      <span class="titlebar-title">DELoc</span>
    </div>

    <!-- Window Controls -->
    <div class="titlebar-controls flex items-center">
      <button class="flex items-center justify-center w-10 h-10 px-2.5 text-white/70 hover:text-white hover:bg-white/10 transition-colors" title="Notifications">
        <Bell class="w-4 h-4" />
      </button>

      <!-- Settings Dropdown Container -->
      <div class="relative flex items-center h-full">
        <!-- Dark overlay to catch outside clicks and close popover -->
        <div v-if="showSettingsMenu" @click="showSettingsMenu = false" class="fixed inset-0 z-[90] cursor-default bg-transparent"></div>

        <button @click="toggleSettingsMenu" class="relative z-[95] flex items-center justify-center w-10 h-10 px-2.5 text-white/70 hover:text-white hover:bg-white/10 transition-colors" :class="{ 'bg-white/10 text-white': showSettingsMenu }" title="Quick Settings & Diagnostics">
          <Settings class="w-4 h-4" />
        </button>

        <!-- Enterprise Quick-Settings & Control Center Popover -->
        <div v-if="showSettingsMenu" class="absolute top-[40px] right-0 w-[348px] bg-white rounded-bl-lg rounded-br-lg shadow-[0_14px_32px_-6px_rgba(11,31,58,0.32)] border border-slate-200 z-[100] text-slate-800 overflow-hidden flex flex-col font-sans cursor-default">

          <!-- 1. Live Engine Health Strip -->
          <div class="px-3.5 py-2.5 bg-slate-50 border-b border-slate-200/80 flex flex-col gap-2">
            <div class="flex items-center justify-between">
              <span class="text-[10px] font-bold text-slate-500 uppercase tracking-wider">Engine Health</span>
              <button
                type="button"
                @click="refreshEngineHealth"
                :disabled="isCheckingHealth"
                class="text-[10px] text-slate-500 hover:text-blue-600 flex items-center gap-1 cursor-pointer transition-colors disabled:opacity-50"
                title="Re-check Docker, Network, and State DB"
              >
                <RefreshCw :class="['w-3 h-3', isCheckingHealth ? 'animate-spin text-blue-600' : '']" />
                <span>Refresh</span>
              </button>
            </div>
            <div class="grid grid-cols-3 gap-1.5 text-[10.5px]">
              <div class="px-2 py-1.5 rounded-md bg-white border border-slate-200/80 flex flex-col gap-0.5">
                <div class="flex items-center gap-1.5 font-semibold text-slate-700">
                  <span :class="['w-1.5 h-1.5 rounded-full shrink-0', engineHealth.dockerConnected ? 'bg-emerald-500' : 'bg-rose-500']"></span>
                  <span>Docker</span>
                </div>
                <span class="font-mono text-[9.5px] text-slate-400 truncate">
                  {{ engineHealth.dockerConnected ? `v${engineHealth.dockerVersion}` : 'Offline' }}
                </span>
              </div>
              <div class="px-2 py-1.5 rounded-md bg-white border border-slate-200/80 flex flex-col gap-0.5">
                <div class="flex items-center gap-1.5 font-semibold text-slate-700">
                  <span :class="['w-1.5 h-1.5 rounded-full shrink-0', engineHealth.networkActive ? 'bg-emerald-500' : 'bg-amber-400']"></span>
                  <span>Network</span>
                </div>
                <span class="font-mono text-[9.5px] text-slate-400 truncate">
                  {{ engineHealth.networkActive ? 'deloc-net' : 'Standby' }}
                </span>
              </div>
              <div class="px-2 py-1.5 rounded-md bg-white border border-slate-200/80 flex flex-col gap-0.5">
                <div class="flex items-center gap-1.5 font-semibold text-slate-700">
                  <span :class="['w-1.5 h-1.5 rounded-full shrink-0', engineHealth.stateDbHealthy ? 'bg-emerald-500' : 'bg-rose-500']"></span>
                  <span>State DB</span>
                </div>
                <span class="font-mono text-[9.5px] text-slate-400 truncate">
                  {{ engineHealth.stateDbHealthy ? 'bbolt OK' : 'Missing' }}
                </span>
              </div>
            </div>
          </div>

          <!-- 2. Storage & Volume Paths -->
          <div class="p-3.5 border-b border-slate-100 flex flex-col gap-2.5">
            <div class="flex items-center justify-between">
              <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">Storage &amp; Volumes</span>
              <span v-if="settingsSavedBadge" class="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-600 bg-emerald-50 border border-emerald-200 px-1.5 py-0.2 rounded">
                <Check class="w-2.5 h-2.5" /> Saved
              </span>
              <span v-else-if="engineHealth.rootVolumeSize" class="font-mono text-[10px] text-slate-500 bg-slate-100 px-1.5 py-0.2 rounded">
                {{ engineHealth.rootVolumeSize }} used
              </span>
            </div>

            <!-- Archive Target Path -->
            <div class="flex flex-col gap-1">
              <label class="text-[11px] text-slate-600 font-medium">Archive Path</label>
              <div class="flex items-center gap-1">
                <div class="relative flex-1 flex items-center">
                  <input
                    type="text"
                    v-model="archivePath"
                    @change="saveSettings"
                    placeholder="~/.deloc/archives"
                    class="w-full bg-slate-50 border border-slate-200 rounded pl-2.5 pr-7 py-1.5 text-[11px] font-mono text-slate-700 outline-none focus:bg-white focus:border-blue-500 transition-all"
                  />
                  <button
                    @click="browseArchivePath"
                    type="button"
                    class="absolute right-1 p-1 text-slate-400 hover:text-blue-600 hover:bg-slate-200/60 rounded transition-colors cursor-pointer"
                    title="Browse folder..."
                  >
                    <FolderOpen class="w-3.5 h-3.5" />
                  </button>
                </div>
                <button
                  @click="openHostFolder(archivePath || '~/.deloc/archives')"
                  type="button"
                  class="p-1.5 text-slate-400 hover:text-blue-600 bg-slate-50 hover:bg-blue-50 border border-slate-200 rounded transition-colors cursor-pointer shrink-0"
                  title="Open in file manager"
                >
                  <ExternalLink class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- Root Volume Path -->
            <div class="flex flex-col gap-1">
              <div class="flex items-center justify-between">
                <label class="text-[11px] text-slate-600 font-medium">Root Volume Path</label>
                <span
                  v-if="!engineHealth.rootVolumeWritable && healthLoaded"
                  class="text-[9.5px] font-semibold text-rose-600 bg-rose-50 px-1.5 py-0.2 rounded border border-rose-200"
                >
                  Not writable
                </span>
                <span v-else class="text-[9.5px] font-mono text-blue-600 bg-blue-50 px-1.5 py-0.2 rounded border border-blue-200/50">
                  /&lt;service&gt;/
                </span>
              </div>
              <div class="flex items-center gap-1">
                <div class="relative flex-1 flex items-center">
                  <input
                    type="text"
                    v-model="rootVolumePath"
                    @change="saveSettings"
                    placeholder="~/.deloc/data"
                    class="w-full bg-slate-50 border border-slate-200 rounded pl-2.5 pr-7 py-1.5 text-[11px] font-mono text-slate-700 outline-none focus:bg-white focus:border-blue-500 transition-all"
                  />
                  <button
                    @click="browseRootVolumePath"
                    type="button"
                    class="absolute right-1 p-1 text-slate-400 hover:text-blue-600 hover:bg-slate-200/60 rounded transition-colors cursor-pointer"
                    title="Browse folder..."
                  >
                    <FolderOpen class="w-3.5 h-3.5" />
                  </button>
                </div>
                <button
                  @click="openHostFolder(rootVolumePath || '~/.deloc/data')"
                  type="button"
                  class="p-1.5 text-slate-400 hover:text-blue-600 bg-slate-50 hover:bg-blue-50 border border-slate-200 rounded transition-colors cursor-pointer shrink-0"
                  title="Open in file manager"
                >
                  <ExternalLink class="w-3.5 h-3.5" />
                </button>
              </div>
              <span v-if="engineHealth.runningServices > 0" class="text-[10px] text-amber-700 leading-tight">
                {{ engineHealth.runningServices }} running container(s) will keep current mount until restarted.
              </span>
            </div>
          </div>

          <!-- 3. App Preferences (Theme + Lifecycle Toggles) -->
          <div class="p-3.5 border-b border-slate-100 flex flex-col gap-2.5">
            <span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">Preferences</span>

            <!-- Theme Switcher -->
            <div class="flex items-center justify-between gap-2">
              <span class="text-[11px] text-slate-600 font-medium">Appearance</span>
              <div class="inline-flex rounded-md bg-slate-100 p-0.5 border border-slate-200">
                <button
                  type="button"
                  @click="setTheme('light')"
                  :class="['px-2 py-1 text-[10.5px] font-medium rounded flex items-center gap-1 cursor-pointer transition-all', currentTheme === 'light' ? 'bg-white text-[#0b1f3a] shadow-xs font-semibold' : 'text-slate-500 hover:text-slate-800']"
                >
                  <Sun class="w-3 h-3" /> Light
                </button>
                <button
                  type="button"
                  @click="setTheme('dark')"
                  :class="['px-2 py-1 text-[10.5px] font-medium rounded flex items-center gap-1 cursor-pointer transition-all', currentTheme === 'dark' ? 'bg-white text-[#0b1f3a] shadow-xs font-semibold' : 'text-slate-500 hover:text-slate-800']"
                >
                  <Moon class="w-3 h-3" /> Dark
                </button>
                <button
                  type="button"
                  @click="setTheme('system')"
                  :class="['px-2 py-1 text-[10.5px] font-medium rounded flex items-center gap-1 cursor-pointer transition-all', currentTheme === 'system' ? 'bg-white text-[#0b1f3a] shadow-xs font-semibold' : 'text-slate-500 hover:text-slate-800']"
                >
                  <Monitor class="w-3 h-3" /> System
                </button>
              </div>
            </div>

            <!-- Stop containers on exit toggle -->
            <label class="flex items-center justify-between cursor-pointer pt-0.5">
              <div>
                <div class="text-[11px] text-slate-700 font-medium">Stop containers on exit</div>
                <div class="text-[10px] text-slate-400 leading-tight">Gracefully stop active services when closing DELoc</div>
              </div>
              <button
                type="button"
                @click="toggleStopOnExit"
                :class="['w-8 h-4.5 rounded-full transition-colors relative cursor-pointer shrink-0', stopContainersOnExit ? 'bg-blue-600' : 'bg-slate-300']"
              >
                <span :class="['block w-3.5 h-3.5 rounded-full bg-white shadow transition-transform absolute top-[2px]', stopContainersOnExit ? 'translate-x-[16px]' : 'translate-x-[2px]']"></span>
              </button>
            </label>
          </div>

          <!-- 4. Maintenance & Diagnostics -->
          <div class="px-3.5 py-2.5 border-b border-slate-100 flex items-center gap-2">
            <button
              type="button"
              @click="openHostFolder('~/.deloc')"
              class="flex-1 px-2.5 py-1.5 text-[11px] font-medium text-slate-700 bg-slate-50 hover:bg-slate-100 border border-slate-200 rounded-md flex items-center justify-center gap-1.5 transition-colors cursor-pointer"
              title="Open ~/.deloc state & config directory"
            >
              <FolderOpen class="w-3.5 h-3.5 text-slate-500" />
              <span>App Data Dir</span>
            </button>
            <button
              type="button"
              @click="handleClearCache"
              class="flex-1 px-2.5 py-1.5 text-[11px] font-medium text-slate-700 bg-slate-50 hover:bg-slate-100 border border-slate-200 rounded-md flex items-center justify-center gap-1.5 transition-colors cursor-pointer"
              title="Clear in-memory Docker Hub tags cache"
            >
              <Check v-if="cacheCleared" class="w-3.5 h-3.5 text-emerald-600" />
              <Trash2 v-else class="w-3.5 h-3.5 text-slate-500" />
              <span>{{ cacheCleared ? 'Cleared!' : 'Clear Cache' }}</span>
            </button>
          </div>

          <!-- 5. Compact Enterprise About Footer -->
          <div class="px-3.5 py-2.5 bg-slate-50/90 flex items-center justify-between text-[11px]">
            <div class="flex items-center gap-1.5 text-slate-600">
              <span class="font-bold text-slate-800">DELoc</span>
              <span class="font-mono text-[10px] bg-slate-200/80 text-slate-700 px-1.5 py-0.2 rounded font-semibold">v1.0.0</span>
              <span class="text-slate-400">·</span>
              <a
                href="https://www.linkedin.com/in/koushik-dutta-9797a8209/"
                @click.prevent="openUrl('https://www.linkedin.com/in/koushik-dutta-9797a8209/')"
                class="text-slate-500 hover:text-blue-600 hover:underline cursor-pointer"
                title="Developer LinkedIn"
              >
                Koushik
              </a>
            </div>
            <div class="flex items-center gap-1">
              <button
                type="button"
                @click="copyEmail"
                class="px-1.5 py-1 rounded hover:bg-slate-200/70 text-slate-500 hover:text-slate-800 flex items-center gap-1 text-[10px] cursor-pointer transition-colors"
                :title="emailCopied ? 'Email copied!' : 'Copy developer email (koushik.dutta.py@protonmail.com)'"
              >
                <Check v-if="emailCopied" class="w-3 h-3 text-emerald-600" />
                <Mail v-else class="w-3 h-3" />
                <span>{{ emailCopied ? 'Copied' : 'Email' }}</span>
              </button>
            </div>
          </div>

        </div>
      </div>

      <button class="ctrl-btn minimize ml-2" @click="minimise" title="Minimize">
        <svg width="10" height="2" viewBox="0 0 10 2"><rect width="10" height="2" fill="currentColor"/></svg>
      </button>

      <!-- Button 1: Maximize Window (Keeps Taskbar & Panels) -->
      <button class="ctrl-btn maximise" @click="toggleMaximise" :title="isMaximized ? 'Restore Window' : 'Maximize Window'">
        <svg v-if="!isMaximized" width="10" height="10" viewBox="0 0 10 10">
          <rect x="0.5" y="0.5" width="9" height="9" stroke="currentColor" stroke-width="1.2" fill="none"/>
        </svg>
        <svg v-else width="10" height="10" viewBox="0 0 10 10">
          <rect x="2" y="0" width="8" height="8" stroke="currentColor" stroke-width="1.2" fill="none"/>
          <rect x="0" y="2" width="8" height="8" stroke="currentColor" stroke-width="1.2" fill="none" style="fill: var(--titlebar-bg)"/>
        </svg>
      </button>

      <!-- Button 2: Maximize Fullscreen (Full 24-inch Display Expansion) -->
      <button class="ctrl-btn fullscreen" @click="toggleFullscreen" :title="isFullscreen ? 'Exit Fullscreen' : 'Maximize Fullscreen'">
        <svg v-if="!isFullscreen" width="11" height="11" viewBox="0 0 16 16" fill="currentColor">
          <path d="M1.5 1a.5.5 0 0 0-.5.5v4a.5.5 0 0 1-1 0v-4A1.5 1.5 0 0 1 1.5 0h4a.5.5 0 0 1 0 1h-4zM10 .5a.5.5 0 0 1 .5-.5h4A1.5 1.5 0 0 1 16 1.5v4a.5.5 0 0 1-1 0v-4a.5.5 0 0 0-.5-.5h-4a.5.5 0 0 1-.5-.5zM.5 10a.5.5 0 0 1 .5.5v4a.5.5 0 0 0 .5.5h4a.5.5 0 0 1 0 1h-4A1.5 1.5 0 0 1 0 14.5v-4a.5.5 0 0 1 .5-.5zm15 0a.5.5 0 0 1 .5.5v4a1.5 1.5 0 0 1-1.5 1.5h-4a.5.5 0 0 1 0-1h4a.5.5 0 0 0 .5-.5v-4a.5.5 0 0 1 .5-.5z"/>
        </svg>
        <svg v-else width="11" height="11" viewBox="0 0 16 16" fill="currentColor">
          <path d="M5.5 0a.5.5 0 0 1 .5.5v4A1.5 1.5 0 0 1 4.5 6h-4a.5.5 0 0 1 0-1h4a.5.5 0 0 0 .5-.5v-4a.5.5 0 0 1 .5-.5zm5 0a.5.5 0 0 1 .5.5v4a.5.5 0 0 0 .5.5h4a.5.5 0 0 1 0 1h-4A1.5 1.5 0 0 1 10 4.5v-4a.5.5 0 0 1 .5-.5zM0 10.5a.5.5 0 0 1 1 0v4a.5.5 0 0 0 .5.5h4a.5.5 0 0 1 0 1h-4A1.5 1.5 0 0 1 0 14.5v-4zm10 1a1.5 1.5 0 0 1 1.5-1.5h4a.5.5 0 0 1 0 1h-4a.5.5 0 0 0-.5.5v4a.5.5 0 0 1-1 0v-4z"/>
        </svg>
      </button>

      <button class="ctrl-btn close" @click="quit" title="Close">
        <svg width="10" height="10" viewBox="0 0 10 10">
          <line x1="0" y1="0" x2="10" y2="10" stroke="currentColor" stroke-width="1.5"/>
          <line x1="10" y1="0" x2="0" y2="10" stroke="currentColor" stroke-width="1.5"/>
        </svg>
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  Settings,
  Bell,
  Sun,
  Moon,
  Monitor,
  Mail,
  Check,
  ExternalLink,
  FolderOpen,
  RefreshCw,
  Trash2
} from 'lucide-vue-next'
import {
  GetAppSettings,
  SaveAppSettings,
  SelectDirectory,
  GetEngineHealth,
  OpenFolder,
  ResetAppCache
} from '../../wailsjs/go/bindings/Service.js'
import {
  WindowMinimise,
  WindowToggleMaximise,
  WindowIsMaximised,
  WindowFullscreen,
  WindowUnfullscreen,
  WindowIsFullscreen,
  Quit,
  BrowserOpenURL
} from '../../wailsjs/runtime/runtime.js'

const isMaximized = ref(false)
const isFullscreen = ref(false)
const showSettingsMenu = ref(false)
const currentTheme = ref('light')
const emailCopied = ref(false)
const settingsSavedBadge = ref(false)
const cacheCleared = ref(false)
const isCheckingHealth = ref(false)
const healthLoaded = ref(false)

const archivePath = ref('~/.deloc/archives')
const rootVolumePath = ref('~/.deloc/data')
const stopContainersOnExit = ref(false)

const engineHealth = ref({
  dockerConnected: false,
  dockerVersion: '',
  networkActive: false,
  networkName: 'deloc-net',
  stateDbHealthy: false,
  rootVolumeWritable: true,
  rootVolumeSize: '',
  runningServices: 0
})

async function toggleSettingsMenu() {
  showSettingsMenu.value = !showSettingsMenu.value
  if (showSettingsMenu.value) {
    await refreshEngineHealth()
  }
}

async function refreshEngineHealth() {
  isCheckingHealth.value = true
  try {
    if (typeof GetEngineHealth === 'function') {
      const res = await GetEngineHealth()
      if (res) {
        engineHealth.value = res
        healthLoaded.value = true
      }
    }
  } catch (err) {
    console.warn('Could not check engine health:', err)
  } finally {
    isCheckingHealth.value = false
  }
}

async function loadSettings() {
  try {
    if (typeof GetAppSettings === 'function') {
      const res = await GetAppSettings()
      if (res) {
        if (res.archivePath) archivePath.value = res.archivePath
        if (res.rootVolumePath) rootVolumePath.value = res.rootVolumePath
        if (res.theme) applyThemeClass(res.theme)
        stopContainersOnExit.value = Boolean(res.stopContainersOnExit)
      }
    }
  } catch (err) {
    console.warn('Could not load app settings:', err)
  }
}

async function saveSettings() {
  try {
    if (typeof SaveAppSettings === 'function') {
      await SaveAppSettings({
        archivePath: archivePath.value,
        rootVolumePath: rootVolumePath.value,
        theme: currentTheme.value,
        stopContainersOnExit: stopContainersOnExit.value
      })
      settingsSavedBadge.value = true
      setTimeout(() => {
        settingsSavedBadge.value = false
      }, 2200)
      await refreshEngineHealth()
    }
  } catch (err) {
    console.warn('Could not save app settings:', err)
  }
}

async function toggleStopOnExit() {
  stopContainersOnExit.value = !stopContainersOnExit.value
  await saveSettings()
}

async function openHostFolder(path) {
  try {
    if (typeof OpenFolder === 'function') {
      await OpenFolder(path)
    }
  } catch (err) {
    console.warn('Failed to open folder:', err)
  }
}

async function handleClearCache() {
  try {
    if (typeof ResetAppCache === 'function') {
      await ResetAppCache()
    }
    cacheCleared.value = true
    setTimeout(() => {
      cacheCleared.value = false
    }, 2000)
  } catch (err) {
    console.warn('Failed to clear cache:', err)
  }
}

async function browseArchivePath() {
  try {
    if (typeof SelectDirectory === 'function') {
      const selected = await SelectDirectory('Select Archive Target Directory')
      if (selected) {
        archivePath.value = selected
        await saveSettings()
      }
    }
  } catch (err) {
    console.warn('Directory selection failed:', err)
  }
}

async function browseRootVolumePath() {
  try {
    if (typeof SelectDirectory === 'function') {
      const selected = await SelectDirectory('Select Root Volume Directory')
      if (selected) {
        rootVolumePath.value = selected
        await saveSettings()
      }
    }
  } catch (err) {
    console.warn('Directory selection failed:', err)
  }
}

function openUrl(url) {
  try {
    if (typeof BrowserOpenURL === 'function') {
      BrowserOpenURL(url)
      return
    }
  } catch (e) {
    // ignore
  }
  window.open(url, '_blank')
}

function copyEmail() {
  if (navigator?.clipboard?.writeText) {
    navigator.clipboard.writeText('koushik.dutta.py@protonmail.com')
  }
  emailCopied.value = true
  setTimeout(() => {
    emailCopied.value = false
  }, 2000)
}

function applyThemeClass(theme) {
  currentTheme.value = theme
  if (theme === 'dark') {
    document.documentElement.classList.add('dark')
  } else if (theme === 'system') {
    const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches
    document.documentElement.classList.toggle('dark', prefersDark)
  } else {
    document.documentElement.classList.remove('dark')
  }
}

async function setTheme(theme) {
  applyThemeClass(theme)
  await saveSettings()
}

function minimise() {
  WindowMinimise()
}

async function checkWindowState() {
  try {
    isMaximized.value = await WindowIsMaximised()
    isFullscreen.value = await WindowIsFullscreen()
  } catch (e) {
    // ignore
  }
}

async function toggleMaximise() {
  try {
    if (isFullscreen.value) {
      WindowUnfullscreen()
      isFullscreen.value = false
    }
    WindowToggleMaximise()
    setTimeout(checkWindowState, 150)
  } catch (err) {
    console.error('Maximize toggle error:', err)
  }
}

async function toggleFullscreen() {
  try {
    const full = await WindowIsFullscreen()
    if (full || isFullscreen.value) {
      WindowUnfullscreen()
      isFullscreen.value = false
    } else {
      WindowFullscreen()
      isFullscreen.value = true
    }
    setTimeout(checkWindowState, 150)
  } catch (err) {
    console.error('Fullscreen toggle error:', err)
  }
}

function quit() {
  Quit()
}

onMounted(() => {
  checkWindowState()
  loadSettings()
  window.addEventListener('resize', checkWindowState)
})
</script>

<style scoped>
.titlebar {
  --titlebar-bg: linear-gradient(90deg, #0b1f3a 0%, #16325c 100%);
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 40px;
  background: var(--titlebar-bg);
  border-bottom: 1px solid rgba(148, 163, 184, 0.2);
  box-shadow: 0 1px 4px rgba(11, 31, 58, 0.22);
  user-select: none;
  flex-shrink: 0;
  position: relative;
  z-index: 1000;
}

:global(html.dark) .titlebar {
  --titlebar-bg: #0e1117;
  border-bottom-color: #212633;
  box-shadow: 0 1px 6px rgba(0, 0, 0, 0.5);
}

.titlebar-drag {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 14px;
  flex: 1;
  /* Wails v2 specific dragging property */
  --wails-draggable: drag;
}

.titlebar-logo {
  width: 19px;
  height: 19px;
  object-fit: contain;
  filter: drop-shadow(0 0 4px rgba(56, 189, 248, 0.35));
}

.titlebar-title {
  font-size: 13.5px;
  font-weight: 700;
  color: #f8fafc;
  letter-spacing: 0.5px;
}

.titlebar-controls {
  display: flex;
  align-items: center;
  height: 100%;
  --wails-draggable: no-drag;
}

.ctrl-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 46px;
  height: 40px;
  background: transparent;
  border: none;
  color: rgba(226, 232, 240, 0.7);
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.ctrl-btn:hover {
  background: rgba(255, 255, 255, 0.08);
  color: #ffffff;
}

.ctrl-btn.close:hover {
  background: #e11d48;
  color: #ffffff;
}

.ctrl-btn.maximise:hover,
.ctrl-btn.fullscreen:hover {
  background: rgba(56, 189, 248, 0.14);
  color: #38bdf8;
}
</style>
