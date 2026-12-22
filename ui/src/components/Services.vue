<template>
  <div class="flex flex-col h-full bg-slate-50/50">
    <main class="flex-1 overflow-y-auto p-6">

      <!-- Header -->
      <div class="flex items-center justify-between mb-6">
        <div class="flex items-center gap-2 font-semibold text-slate-700 text-sm tracking-tight">
          <Layers class="w-4 h-4 text-slate-800" />
          Services
        </div>
        <div class="relative w-full max-w-sm drop-shadow-sm">
          <Search class="w-3.5 h-3.5 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search services..."
            class="w-full pl-9 pr-4 py-2 text-xs bg-white border border-slate-200/80 rounded focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 text-slate-700 placeholder-slate-400 transition-all font-medium"
          />
        </div>
      </div>

      <!-- Services Grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
        <div
          v-for="service in filteredServices"
          :key="service.name"
          class="bg-[#f8fafc] rounded-md border shadow-[inset_0_1px_0_rgba(255,255,255,1),0_4px_6px_-2px_rgba(0,0,0,0.05),0_8px_12px_-3px_rgba(0,0,0,0.03)] flex flex-col p-4 transition-all hover:-translate-y-1 hover:shadow-[inset_0_1px_0_rgba(255,255,255,1),0_8px_12px_-3px_rgba(60,120,216,0.15)] group"
          :class="service.status === 'Running' ? 'border-emerald-400/80 ring-1 ring-emerald-400/30' : (service.status === 'Starting' ? 'border-amber-400/80 ring-1 ring-amber-400/30' : 'border-slate-300')"
        >
          <!-- Logo, Name & Actions -->
          <div class="flex items-start justify-between gap-2 mb-2 pb-2.5 border-b border-slate-200/60">
            <div
              @click="handleDetailsClick(service)"
              class="flex items-center gap-2.5 min-w-0 cursor-pointer group/title hover:opacity-90 transition-opacity"
              title="Click to view details"
            >
              <ServiceIcon :name="service.name" class="w-8 h-8 drop-shadow-sm flex-shrink-0" />
              <div class="min-w-0">
                <h3 class="text-[15px] font-bold text-slate-800 leading-tight truncate group-hover/title:text-blue-600 transition-colors">
                  {{ service.name }}
                </h3>
                <div class="text-[10px] text-slate-400 font-mono font-medium leading-none mt-1">{{ service.version }}</div>
              </div>
            </div>

            <!-- Top Right: Status / Details Action -->
            <div class="flex items-center gap-1.5 flex-shrink-0">
              <span
                v-if="!service.isConfigured"
                class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-amber-50 border border-amber-300/80 text-amber-700 select-none"
              >
                <span class="w-1.5 h-1.5 rounded-full bg-amber-500 animate-pulse"></span>
                Setup Required
              </span>
              <template v-else>
                <!-- Live Status Badge -->
                <span
                  :class="[
                    'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold border select-none',
                    service.status === 'Running'
                      ? 'bg-emerald-50 border-emerald-300 text-emerald-700'
                      : service.status === 'Starting'
                      ? 'bg-amber-50 border-amber-300 text-amber-700 animate-pulse'
                      : service.status === 'Stopping'
                      ? 'bg-rose-50 border-rose-300 text-rose-700 animate-pulse'
                      : 'bg-slate-100 border-slate-200 text-slate-500'
                  ]"
                >
                  <RefreshCw v-if="service.status === 'Starting' || service.status === 'Stopping'" class="w-2.5 h-2.5 animate-spin" />
                  <span
                    v-else
                    class="w-1.5 h-1.5 rounded-full"
                    :class="service.status === 'Running' ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'"
                  ></span>
                  <span>{{ service.status }}</span>
                </span>
              </template>
            </div>
          </div>

          <!-- Description -->
          <div class="text-xs text-slate-600 mb-3 leading-relaxed">{{ service.description }}</div>

          <!-- Metadata & Inspect Link (Configured State) -->
          <div v-if="service.isConfigured" class="mb-4 flex flex-col p-2.5 rounded-lg bg-slate-50/80 border border-slate-200/70 text-xs">
            <!-- Scrollable Metadata Area: Full Docker Image Tag & All Ports -->
            <div class="overflow-x-auto pb-1.5 space-y-1.5 custom-meta-scroll">
              <div class="flex items-center gap-2 whitespace-nowrap">
                <span class="text-slate-400 font-medium text-[11px] shrink-0">Docker Image:</span>
                <span class="font-mono text-slate-800 text-[11px] font-medium bg-white px-1.5 py-0.5 rounded border border-slate-200/70 select-all">
                  {{ service.config?.image || (service.repos?.[0] + ':' + service.defaultTag) }}
                </span>
              </div>
              <div class="flex items-center gap-2 whitespace-nowrap">
                <span class="text-slate-400 font-medium text-[11px] shrink-0">Port(s) Used:</span>
                <span class="font-mono text-slate-800 text-[11px] font-medium bg-white px-1.5 py-0.5 rounded border border-slate-200/70 select-all">
                  {{ service.endpoints?.map(e => e.port).filter(Boolean).join(', ') || service.port || '5432' }}
                </span>
              </div>
            </div>

            <!-- Inspect Link -->
            <div class="pt-1.5 border-t border-slate-200/60 flex items-center justify-end">
              <button
                @click.stop="handleDetailsClick(service)"
                class="inline-flex items-center gap-1 text-[11px] font-semibold text-blue-600 hover:text-blue-700 hover:underline cursor-pointer"
                title="Inspect configuration, schema, connections, and live terminal"
              >
                <span>Click here to inspect</span>
                <ExternalLink class="w-3 h-3" />
              </button>
            </div>
          </div>

          <!-- Action Buttons -->
          <!-- Unconfigured State: Auto vs Manual Configure -->
          <div v-if="!service.isConfigured" class="flex items-center gap-2 mt-auto pt-3 border-t border-slate-100">
            <button
              @click="handleAutoConfigure(service)"
              :disabled="isConfiguring"
              class="flex-1 flex items-center justify-center gap-1.5 py-2 rounded text-[11px] font-semibold bg-blue-600 hover:bg-blue-700 active:bg-blue-800 text-white shadow-sm transition-all active:scale-95 cursor-pointer disabled:opacity-60"
              title="Checks local image, downloads if missing, and configures defaults from services.json"
            >
              <RefreshCw v-if="isConfiguring" class="w-3 h-3 animate-spin" />
              <Zap v-else class="w-3 h-3" />
              <span>{{ isConfiguring ? 'Downloading & Configuring...' : 'Auto Configure' }}</span>
            </button>
            <button
              @click="handleManualConfigure(service)"
              :disabled="isConfiguring"
              class="flex-1 flex items-center justify-center gap-1.5 py-2 rounded text-[11px] font-semibold bg-white hover:bg-slate-50 active:bg-slate-100 border border-slate-300 text-slate-700 shadow-sm transition-all active:scale-95 cursor-pointer disabled:opacity-60"
              title="Open settings modal to customize configuration"
            >
              <SlidersHorizontal class="w-3 h-3 text-slate-500" />
              <span>Manual Configure</span>
            </button>
          </div>

          <!-- Configured State: Single Row with Equal Width (Start/Stop, Reconfigure, Disable) -->
          <div v-else class="flex items-center gap-2 mt-auto pt-3 border-t border-slate-100">
            <!-- Start / Stop Button -->
            <button
              @click="toggleService(service)"
              :disabled="service.status === 'Starting' || service.status === 'Stopping'"
              :class="[
                'flex-1 flex items-center justify-center gap-1.5 py-1.5 px-2 rounded text-[11px] font-semibold transition-all shadow-sm cursor-pointer disabled:opacity-75 disabled:cursor-not-allowed',
                service.status === 'Running'
                  ? 'bg-rose-600 hover:bg-rose-700 text-white shadow-rose-900/20'
                  : service.status === 'Starting'
                  ? 'bg-amber-500 text-white shadow-amber-900/20'
                  : service.status === 'Stopping'
                  ? 'bg-rose-400 text-white shadow-rose-900/20'
                  : 'bg-emerald-600 hover:bg-emerald-700 text-white shadow-emerald-900/20'
              ]"
            >
              <RefreshCw v-if="service.status === 'Starting' || service.status === 'Stopping'" class="w-3 h-3 animate-spin" />
              <Square v-else-if="service.status === 'Running'" class="w-2.5 h-2.5" fill="currentColor" />
              <Play v-else class="w-2.5 h-2.5" fill="currentColor" />
              <span>
                {{ service.status === 'Starting' ? 'Starting...' : service.status === 'Stopping' ? 'Stopping...' : service.status === 'Running' ? 'Stop' : 'Start' }}
              </span>
            </button>

            <!-- Reconfigure Button (Original auto-config lock restored) -->
            <button
              @click="openConfig(service)"
              :disabled="service.configType === 'auto' || service.status === 'Starting' || service.status === 'Stopping'"
              :title="service.configType === 'auto' ? 'Reconfiguration is disabled because this service was auto-configured from services.json' : 'Reconfigure service parameters'"
              :class="[
                'flex-1 flex items-center justify-center gap-1.5 py-1.5 px-2 rounded text-[11px] font-semibold shadow-sm transition-all border',
                service.configType === 'auto' || service.status === 'Starting' || service.status === 'Stopping'
                  ? 'bg-slate-50 border-slate-200 text-slate-400 cursor-not-allowed opacity-60'
                  : 'bg-slate-100 hover:bg-slate-200 active:bg-slate-300 border-slate-300/80 text-slate-700 cursor-pointer active:scale-95'
              ]"
            >
              <SlidersHorizontal class="w-3 h-3 text-slate-500" />
              <span>Reconfigure</span>
            </button>

            <!-- Disable Service Button -->
            <button
              @click="openDisableModal(service)"
              :disabled="service.status === 'Starting' || service.status === 'Stopping'"
              class="flex-1 flex items-center justify-center gap-1.5 py-1.5 px-2 rounded text-[11px] font-semibold bg-white hover:bg-rose-50 active:bg-rose-100 border border-slate-200 hover:border-rose-200 text-slate-600 hover:text-rose-600 shadow-xs transition-all cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
              title="Disable service and tear down container"
            >
              <Trash2 class="w-3 h-3 text-rose-500" />
              <span>Disable</span>
            </button>
          </div>
        </div>

        <div v-if="filteredServices.length === 0" class="col-span-full py-12 text-center text-slate-400">
          No services match your search query.
        </div>
      </div>
    </main>

    <!-- ── Configure Modal ── -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="showConfigModal"
          class="fixed inset-0 z-[200] flex items-center justify-center bg-black/40 backdrop-blur-[2px]"
          @click.self="showConfigModal = false"
        >
          <div class="bg-white rounded-xl shadow-2xl border border-slate-200 w-[620px] max-w-[95vw] flex flex-col overflow-hidden">

            <!-- Modal Header -->
            <div class="flex items-center justify-between px-5 py-3.5 border-b border-slate-100 bg-slate-50">
              <div class="flex items-center gap-2.5">
                <ServiceIcon :name="selectedService.name" class="w-6 h-6 drop-shadow-sm" />
                <span class="font-semibold text-slate-800 text-sm tracking-tight">Configure — {{ selectedService.name }}</span>
              </div>
              <button @click="showConfigModal = false" class="text-slate-400 hover:text-slate-700 transition-colors p-1 rounded hover:bg-slate-100 cursor-pointer">
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Modal Tabs -->
            <div class="flex items-center border-b border-slate-200 bg-slate-50/50 px-5 pt-1.5 gap-2">
              <button
                type="button"
                @click="configTab = 'resources'"
                :class="[
                  'px-3 py-2 text-xs font-semibold border-b-2 -mb-px transition-colors flex items-center gap-1.5 cursor-pointer',
                  configTab === 'resources'
                    ? 'border-blue-600 text-blue-600 bg-white rounded-t'
                    : 'border-transparent text-slate-500 hover:text-slate-700'
                ]"
              >
                <Cpu class="w-3.5 h-3.5" />
                <span>Image &amp; Resources</span>
              </button>

              <button
                type="button"
                @click="configTab = 'tuning'"
                :class="[
                  'px-3 py-2 text-xs font-semibold border-b-2 -mb-px transition-colors flex items-center gap-1.5 cursor-pointer',
                  configTab === 'tuning'
                    ? 'border-blue-600 text-blue-600 bg-white rounded-t'
                    : 'border-transparent text-slate-500 hover:text-slate-700'
                ]"
              >
                <SlidersHorizontal class="w-3.5 h-3.5" />
                <span>Service Tuning</span>
              </button>

              <button
                v-if="selectedService?.name === 'HDFS'"
                type="button"
                @click="configTab = 'mounts'"
                :class="[
                  'px-3 py-2 text-xs font-semibold border-b-2 -mb-px transition-colors flex items-center gap-1.5 cursor-pointer',
                  configTab === 'mounts'
                    ? 'border-blue-600 text-blue-600 bg-white rounded-t'
                    : 'border-transparent text-slate-500 hover:text-slate-700'
                ]"
              >
                <HardDrive class="w-3.5 h-3.5" />
                <span>Storage &amp; Mounts</span>
              </button>
            </div>

            <!-- Modal Body -->
            <div class="px-5 py-4 space-y-4 max-h-[75vh] overflow-y-auto">

              <!-- TAB 1: Resources & Docker Image -->
              <div v-if="configTab === 'resources'" class="space-y-4">
                <!-- Docker Image Section -->
                <div class="space-y-3 bg-slate-50/70 p-3.5 rounded-lg border border-slate-200/80">
                  <div class="flex items-center justify-between">
                    <label class="block text-xs font-semibold text-slate-700 uppercase tracking-wide">Docker Image</label>
                    <span class="text-[10px] text-slate-400 font-mono">Docker Hub registry</span>
                  </div>

                  <!-- Repository & Tag Pickers -->
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                    <!-- Image / Repository Dropdown -->
                    <div>
                      <label class="block text-[11px] font-medium text-slate-600 mb-1">Image Repository</label>
                      <select
                        v-model="selectedRepoChoice"
                        @change="onRepoChoiceChange"
                        class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500"
                      >
                        <option v-for="repo in selectedService.repos" :key="repo" :value="repo">
                          {{ repo }}
                        </option>
                        <option value="__custom__">Custom Repository...</option>
                      </select>
                    </div>

                    <!-- Tag Dropdown from Docker Hub -->
                    <div>
                      <div class="flex items-center justify-between mb-1">
                        <label class="block text-[11px] font-medium text-slate-600">Tag / Version</label>
                        <button
                          type="button"
                          @click="fetchTagsForRepo(activeRepo)"
                          :disabled="isLoadingTags"
                          class="text-[10px] text-blue-600 hover:text-blue-800 flex items-center gap-1 transition-colors disabled:opacity-50 cursor-pointer"
                          title="Re-fetch tags from Docker Hub"
                        >
                          <RefreshCw :class="['w-2.5 h-2.5', isLoadingTags ? 'animate-spin' : '']" />
                          <span>Refresh</span>
                        </button>
                      </div>

                      <div class="relative">
                        <select
                          v-model="selectedTagChoice"
                          @change="onTagChoiceChange"
                          :disabled="isLoadingTags"
                          class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 disabled:bg-slate-100 disabled:text-slate-400"
                        >
                          <option v-if="isLoadingTags" value="" disabled>Fetching Docker Hub tags...</option>
                          <option v-else-if="availableTags.length === 0" value="latest">latest (default)</option>
                          <option v-for="tag in availableTags" :key="tag" :value="tag">
                            {{ tag }}
                          </option>
                          <option value="__custom__">Custom tag...</option>
                        </select>
                      </div>
                    </div>
                  </div>

                  <!-- Custom Repo Input (shown if user selects custom) -->
                  <div v-if="selectedRepoChoice === '__custom__'" class="space-y-1 pt-1">
                    <div class="flex items-center gap-2">
                      <input
                        v-model="customRepoInput"
                        @blur="onCustomRepoBlur"
                        @keyup.enter="onCustomRepoBlur"
                        type="text"
                        placeholder="e.g. library/postgres, apache/spark, myorg/repo"
                        class="flex-1 px-3 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 font-mono"
                      />
                      <button
                        type="button"
                        @click="onCustomRepoBlur"
                        class="px-2.5 py-1.5 text-xs bg-slate-200 hover:bg-slate-300 text-slate-700 rounded-md font-medium transition-colors cursor-pointer"
                      >
                        Fetch
                      </button>
                    </div>
                  </div>

                  <!-- Full Image Path (Free Text) -->
                  <div class="space-y-1 pt-1">
                    <label class="block text-[11px] font-medium text-slate-600">Full Image Path (editable)</label>
                    <div class="relative">
                      <input
                        v-model="configForm.fullImage"
                        @input="onFullImageManualInput"
                        type="text"
                        placeholder="e.g. apache/kafka:latest"
                        class="w-full px-3 py-2 text-xs border border-slate-200 rounded-md bg-white text-slate-800 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 font-mono font-medium shadow-inner"
                      />
                    </div>
                    <p v-if="fetchTagError" class="text-[10px] text-amber-600 leading-tight mt-1">
                      Notice: {{ fetchTagError }} You can still type any custom image &amp; tag above.
                    </p>
                    <p v-else class="text-[10px] text-slate-400 leading-tight">
                      Select from the presets or freely type any custom image name and tag.
                    </p>
                  </div>
                </div>

                <!-- Dynamic Allotment Toggle -->
                <div class="flex items-center justify-between py-2 px-3 bg-blue-50 border border-blue-100 rounded-lg">
                  <div>
                    <div class="text-xs font-semibold text-slate-700">Dynamic Allotment</div>
                    <div class="text-[11px] text-slate-500 mt-0.5">Let DELoc auto-manage CPU &amp; memory based on availability</div>
                  </div>
                  <!-- Toggle switch -->
                  <button
                    @click="configForm.dynamic = !configForm.dynamic"
                    :class="[
                      'relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 focus:outline-none',
                      configForm.dynamic ? 'bg-blue-500' : 'bg-slate-300'
                    ]"
                  >
                    <span
                      :class="[
                        'pointer-events-none inline-block h-4 w-4 rounded-full bg-white shadow transform transition-transform duration-200',
                        configForm.dynamic ? 'translate-x-4' : 'translate-x-0'
                      ]"
                    />
                  </button>
                </div>

                <!-- Warning when Dynamic Allocation is Disabled -->
                <div v-if="!configForm.dynamic" class="flex items-start gap-2.5 p-3 bg-amber-50 border border-amber-200/80 rounded-lg text-amber-900 text-xs transition-all">
                  <CircleAlert class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
                  <div class="space-y-0.5">
                    <span class="font-semibold text-amber-900">Manual Resource Allocation Active</span>
                    <p class="text-[11px] text-amber-700 leading-normal">
                      Dynamic auto-scaling is turned off. Setting fixed CPU or memory limits too low can trigger container crashes (OOM kills), while setting them too high may impact system performance.
                    </p>
                  </div>
                </div>

                <!-- CPU & Memory (greyed when dynamic) -->
                <div class="grid grid-cols-2 gap-3">
                  <!-- CPU Cores -->
                  <div class="space-y-1.5">
                    <label :class="['block text-xs font-semibold uppercase tracking-wide', configForm.dynamic ? 'text-slate-300' : 'text-slate-600']">
                      CPU Cores
                    </label>
                    <input
                      v-model.number="configForm.cpuCores"
                      type="number"
                      min="0.5"
                      step="0.5"
                      placeholder="Auto"
                      :disabled="configForm.dynamic"
                      :class="[
                        'w-full px-3 py-2 text-sm border rounded-md font-mono focus:outline-none transition-all',
                        configForm.dynamic
                          ? 'bg-slate-50 border-slate-100 text-slate-300 cursor-not-allowed placeholder-slate-300'
                          : 'bg-white border-slate-200 text-slate-700 placeholder-slate-400 focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500'
                      ]"
                    />
                  </div>

                  <!-- Memory -->
                  <div class="space-y-1.5">
                    <label :class="['block text-xs font-semibold uppercase tracking-wide', configForm.dynamic ? 'text-slate-300' : 'text-slate-600']">
                      Memory
                    </label>
                    <div class="flex gap-1.5">
                      <input
                        v-model="configForm.memory"
                        type="text"
                        placeholder="Auto"
                        :disabled="configForm.dynamic"
                        :class="[
                          'flex-1 min-w-0 px-3 py-2 text-sm border rounded-md font-mono focus:outline-none transition-all',
                          configForm.dynamic
                            ? 'bg-slate-50 border-slate-100 text-slate-300 cursor-not-allowed placeholder-slate-300'
                            : 'bg-white border-slate-200 text-slate-700 placeholder-slate-400 focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500'
                        ]"
                      />
                      <select
                        v-model="configForm.memoryUnit"
                        :disabled="configForm.dynamic"
                        :class="[
                          'px-2 py-2 text-xs border rounded-md focus:outline-none transition-all',
                          configForm.dynamic
                            ? 'bg-slate-50 border-slate-100 text-slate-300 cursor-not-allowed'
                            : 'bg-white border-slate-200 text-slate-700 focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500'
                        ]"
                      >
                        <option>MB</option>
                        <option>GB</option>
                      </select>
                    </div>
                  </div>
                </div>

                <!-- Container Allocation Breakdown -->
                <div class="space-y-2 pt-1">
                  <div class="flex items-center justify-between">
                    <div class="flex items-center gap-1.5 text-xs font-semibold text-slate-700 uppercase tracking-wide">
                      <Layers class="w-3.5 h-3.5 text-blue-500" />
                      <span>Container Allocation Breakdown</span>
                    </div>
                    <span class="text-[10px] font-medium px-2 py-0.5 rounded-full bg-slate-100 text-slate-600 border border-slate-200/80">
                      {{ containerResourceBreakdown.length }} {{ containerResourceBreakdown.length === 1 ? 'Container' : 'Containers' }}
                    </span>
                  </div>

                  <div class="rounded-lg border border-slate-200/80 bg-slate-50/60 divide-y divide-slate-100 overflow-hidden">
                    <div
                      v-for="item in containerResourceBreakdown"
                      :key="item.container"
                      class="flex items-center justify-between px-3 py-2 text-xs hover:bg-slate-100/50 transition-colors"
                    >
                      <div class="min-w-0 pr-2">
                        <div class="font-medium text-slate-800 truncate flex items-center gap-1.5">
                          <span>{{ item.role }}</span>
                          <span v-if="item.pct !== 'Dynamic'" class="text-[10px] text-slate-400 font-normal">({{ item.pct }})</span>
                        </div>
                        <div class="font-mono text-[11px] text-slate-400 truncate">{{ item.container }}</div>
                      </div>
                      <div class="flex items-center gap-2 shrink-0">
                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-blue-50 text-blue-700 border border-blue-100 text-[11px] font-mono">
                          <Cpu class="w-3 h-3 text-blue-500" />
                          {{ item.cpu }}
                        </span>
                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-amber-50 text-amber-700 border border-amber-100 text-[11px] font-mono">
                          <HardDrive class="w-3 h-3 text-amber-500" />
                          {{ item.memory }}
                        </span>
                      </div>
                    </div>
                  </div>

                  <p class="text-[10px] text-slate-400 leading-tight">
                    Total budget is dynamically distributed across containers so masters, brokers, and workers remain stable without host memory exhaustion.
                  </p>
                </div>
              </div>

              <!-- TAB 2: Customized Service Tuning -->
              <div v-else-if="configTab === 'tuning'" class="space-y-4">

                <!-- HDFS Tuning -->
                <div v-if="selectedService.name === 'HDFS'" class="space-y-3.5">
                  <!-- DataNodes Count -->
                  <div class="bg-slate-50/80 p-3.5 rounded-lg border border-slate-200/80 space-y-2.5">
                    <div class="flex items-center justify-between">
                      <label class="text-xs font-semibold text-slate-700 uppercase tracking-wide">DataNodes Count</label>
                      <span class="text-xs font-mono font-bold bg-blue-100 text-blue-700 px-2 py-0.5 rounded">{{ serviceConfigs.HDFS.dataNodes }} DataNode(s)</span>
                    </div>
                    <input type="range" min="1" max="3" step="1" v-model.number="serviceConfigs.HDFS.dataNodes" class="w-full accent-blue-600 cursor-pointer" />
                    <div class="flex justify-between text-[10px] text-slate-400 font-mono">
                      <span>1 (Minimal Dev)</span>
                      <span>2 (Balanced)</span>
                      <span>3 (Resilient Cluster)</span>
                    </div>
                  </div>

                  <!-- Topology: Replicas & Block Size -->
                  <div class="grid grid-cols-2 gap-3">
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80">
                      <label class="block text-[11px] font-semibold text-slate-700 mb-1">Replication Factor</label>
                      <select v-model.number="serviceConfigs.HDFS.replicationFactor" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700">
                        <option :value="1">1 (Recommended for local dev)</option>
                        <option :value="2">2</option>
                        <option :value="3">3</option>
                      </select>
                    </div>
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80">
                      <label class="block text-[11px] font-semibold text-slate-700 mb-1">Default Block Size</label>
                      <select v-model="serviceConfigs.HDFS.blockSize" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 font-mono">
                        <option value="32MB">32 MB</option>
                        <option value="64MB">64 MB (Default)</option>
                        <option value="128MB">128 MB</option>
                      </select>
                    </div>
                  </div>

                  <!-- JVM Heap & Trash Retention -->
                  <div class="grid grid-cols-2 gap-3">
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80">
                      <div class="flex items-center gap-1 text-[11px] font-semibold text-slate-700 mb-1">
                        <Cpu class="w-3 h-3 text-slate-500" />
                        <span>Hadoop JVM Heap</span>
                      </div>
                      <select v-model="serviceConfigs.HDFS.jvmHeap" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 font-mono">
                        <option value="512M">512 MB (Lightweight)</option>
                        <option value="1024M">1024 MB (Default Dev)</option>
                        <option value="2048M">2048 MB (Heavy ETL)</option>
                      </select>
                    </div>
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80">
                      <div class="flex items-center gap-1 text-[11px] font-semibold text-slate-700 mb-1">
                        <HardDrive class="w-3 h-3 text-slate-500" />
                        <span>Trash Retention</span>
                      </div>
                      <select v-model.number="serviceConfigs.HDFS.trashInterval" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white text-slate-700 font-mono">
                        <option :value="0">0 min (Instant Purge / Save Disk)</option>
                        <option :value="60">60 mins (1 Hour)</option>
                        <option :value="1440">1440 mins (1 Day)</option>
                      </select>
                    </div>
                  </div>

                  <!-- Permission Enforcement Toggle -->
                  <div class="flex items-center justify-between p-3 bg-slate-50/80 border border-slate-200/80 rounded-lg">
                    <div class="pr-2">
                      <div class="flex items-center gap-1.5">
                        <span class="text-xs font-semibold text-slate-700">Enforce File Permissions</span>
                        <span :class="['text-[10px] px-1.5 py-0.2 rounded font-mono', serviceConfigs.HDFS.permissionsEnabled ? 'bg-amber-100 text-amber-700' : 'bg-emerald-100 text-emerald-700 font-semibold']">
                          {{ serviceConfigs.HDFS.permissionsEnabled ? 'Strict ACLs' : 'Permissive (Dev)' }}
                        </span>
                      </div>
                      <div class="text-[10px] text-slate-500 mt-0.5">
                        {{ serviceConfigs.HDFS.permissionsEnabled ? 'Enforces POSIX file ownership and supergroup permissions' : 'Disables strict checking so Spark/Trino/Hive can read/write freely without permission errors' }}
                      </div>
                    </div>
                    <input type="checkbox" v-model="serviceConfigs.HDFS.permissionsEnabled" class="w-4 h-4 rounded text-blue-600 accent-blue-600 cursor-pointer shrink-0" />
                  </div>

                  <!-- WebHDFS REST API & CORS -->
                  <div class="space-y-2 p-3 bg-slate-50/80 border border-slate-200/80 rounded-lg">
                    <div class="flex items-center justify-between">
                      <div>
                        <div class="text-xs font-semibold text-slate-700">Enable WebHDFS REST API</div>
                        <div class="text-[10px] text-slate-500">Allow HTTP REST filesystem operations via port 9870</div>
                      </div>
                      <input type="checkbox" v-model="serviceConfigs.HDFS.webhdfs" class="w-4 h-4 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                    </div>

                    <div v-if="serviceConfigs.HDFS.webhdfs" class="pt-2 border-t border-slate-200/60 flex items-center justify-between">
                      <div>
                        <div class="text-xs font-medium text-slate-700">Browser CORS Support</div>
                        <div class="text-[10px] text-slate-400">Allow web apps and browser notebooks to query WebHDFS directly</div>
                      </div>
                      <input type="checkbox" v-model="serviceConfigs.HDFS.webhdfsCors" class="w-4 h-4 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                    </div>
                  </div>

                  <!-- Bootstrap Common Directories -->
                  <div class="p-3 bg-slate-50/80 border border-slate-200/80 rounded-lg space-y-2">
                    <div>
                      <div class="text-xs font-semibold text-slate-700">Bootstrap Common Directories</div>
                      <div class="text-[10px] text-slate-500">Auto-create essential HDFS paths during startup so ecosystem tools work immediately</div>
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1">
                      <label class="flex items-center gap-2 p-2 rounded bg-white border border-slate-200 text-xs cursor-pointer hover:bg-slate-50/80 transition-colors">
                        <input type="checkbox" v-model="serviceConfigs.HDFS.bootstrapDirs.tmp" class="w-3.5 h-3.5 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-mono font-medium text-slate-800 text-[11px]">/tmp</div>
                          <div class="text-[9px] text-slate-400">chmod 777 for jobs</div>
                        </div>
                      </label>
                      <label class="flex items-center gap-2 p-2 rounded bg-white border border-slate-200 text-xs cursor-pointer hover:bg-slate-50/80 transition-colors">
                        <input type="checkbox" v-model="serviceConfigs.HDFS.bootstrapDirs.hiveWarehouse" class="w-3.5 h-3.5 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-mono font-medium text-slate-800 text-[11px]">/user/hive/warehouse</div>
                          <div class="text-[9px] text-slate-400">Hive Metastore data</div>
                        </div>
                      </label>
                      <label class="flex items-center gap-2 p-2 rounded bg-white border border-slate-200 text-xs cursor-pointer hover:bg-slate-50/80 transition-colors">
                        <input type="checkbox" v-model="serviceConfigs.HDFS.bootstrapDirs.sparkEvents" class="w-3.5 h-3.5 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-mono font-medium text-slate-800 text-[11px]">/spark-events</div>
                          <div class="text-[9px] text-slate-400">Spark History Server</div>
                        </div>
                      </label>
                    </div>
                  </div>
                </div>

                <!-- Spark Tuning -->
                <div v-else-if="selectedService.name === 'Spark'" class="space-y-3.5">
                  <div class="bg-slate-50/80 p-3.5 rounded-lg border border-slate-200/80 space-y-2.5">
                    <div class="flex items-center justify-between">
                      <label class="text-xs font-semibold text-slate-700 uppercase tracking-wide">Worker Instances</label>
                      <span class="text-xs font-mono font-bold bg-blue-100 text-blue-700 px-2 py-0.5 rounded">{{ serviceConfigs.Spark.workers }} Worker Node(s)</span>
                    </div>
                    <input type="range" min="1" max="3" step="1" v-model.number="serviceConfigs.Spark.workers" class="w-full accent-blue-600 cursor-pointer" />
                    <div class="flex justify-between text-[10px] text-slate-400 font-mono">
                      <span>1 Worker</span>
                      <span>2 Workers</span>
                      <span>3 Workers</span>
                    </div>
                  </div>

                  <div class="space-y-2">
                    <label class="text-[11px] font-semibold text-slate-700 uppercase tracking-wide">Table Formats &amp; Lakehouse JARs</label>
                    <div class="grid grid-cols-2 gap-2">
                      <label class="flex items-center gap-2 p-2.5 bg-slate-50/80 border border-slate-200/80 rounded-lg text-xs cursor-pointer hover:bg-slate-100/70">
                        <input type="checkbox" v-model="serviceConfigs.Spark.iceberg" class="rounded accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-semibold text-slate-800">Apache Iceberg</div>
                          <div class="text-[10px] text-slate-500">Auto-inject iceberg-spark-runtime</div>
                        </div>
                      </label>
                      <label class="flex items-center gap-2 p-2.5 bg-slate-50/80 border border-slate-200/80 rounded-lg text-xs cursor-pointer hover:bg-slate-100/70">
                        <input type="checkbox" v-model="serviceConfigs.Spark.deltaLake" class="rounded accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-semibold text-slate-800">Delta Lake</div>
                          <div class="text-[10px] text-slate-500">Auto-inject delta-spark extension</div>
                        </div>
                      </label>
                    </div>
                  </div>

                  <div class="flex items-center justify-between p-3 bg-slate-50/80 border border-slate-200/80 rounded-lg">
                    <div>
                      <div class="text-xs font-semibold text-slate-700">Spark History Server</div>
                      <div class="text-[10px] text-slate-500">Persist and inspect completed application event logs</div>
                    </div>
                    <input type="checkbox" v-model="serviceConfigs.Spark.historyServer" class="w-4 h-4 rounded text-blue-600 accent-blue-600 cursor-pointer" />
                  </div>
                </div>

                <!-- PostgreSQL Tuning -->
                <div v-else-if="selectedService.name === 'PostgreSQL'" class="space-y-3.5">
                  <div class="grid grid-cols-2 gap-3">
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Database Name</label>
                      <input type="text" v-model="serviceConfigs.PostgreSQL.dbName" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Superuser Password</label>
                      <input type="text" v-model="serviceConfigs.PostgreSQL.password" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                  </div>

                  <div class="space-y-2">
                    <label class="text-[11px] font-semibold text-slate-700 uppercase tracking-wide">Popular Data Extensions</label>
                    <div class="grid grid-cols-2 gap-2">
                      <label class="flex items-center gap-2 p-2.5 bg-slate-50/80 border border-slate-200/80 rounded-lg text-xs cursor-pointer hover:bg-slate-100/70">
                        <input type="checkbox" v-model="serviceConfigs.PostgreSQL.enablePgvector" class="rounded accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-semibold text-slate-800">pgvector</div>
                          <div class="text-[10px] text-slate-500">Vector embeddings for AI/RAG</div>
                        </div>
                      </label>
                      <label class="flex items-center gap-2 p-2.5 bg-slate-50/80 border border-slate-200/80 rounded-lg text-xs cursor-pointer hover:bg-slate-100/70">
                        <input type="checkbox" v-model="serviceConfigs.PostgreSQL.enablePostGIS" class="rounded accent-blue-600 cursor-pointer" />
                        <div>
                          <div class="font-semibold text-slate-800">PostGIS</div>
                          <div class="text-[10px] text-slate-500">Geospatial queries &amp; shapes</div>
                        </div>
                      </label>
                    </div>
                  </div>
                </div>

                <!-- MongoDB Tuning -->
                <div v-else-if="selectedService.name === 'MongoDB'" class="space-y-3.5">
                  <div class="grid grid-cols-3 gap-3">
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Initial Database</label>
                      <input type="text" v-model="serviceConfigs.MongoDB.dbName" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Root Username</label>
                      <input type="text" v-model="serviceConfigs.MongoDB.user" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                    <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Root Password</label>
                      <input type="text" v-model="serviceConfigs.MongoDB.password" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                  </div>

                  <div class="bg-slate-50/80 p-3 rounded-lg border border-slate-200/80 grid grid-cols-2 gap-3">
                    <div class="space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Host Port</label>
                      <input type="number" v-model.number="serviceConfigs.MongoDB.port" class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-white font-mono text-slate-700" />
                    </div>
                    <div class="space-y-1">
                      <label class="block text-[11px] font-semibold text-slate-700">Storage Engine</label>
                      <input type="text" value="WiredTiger (Default)" disabled class="w-full px-2.5 py-1.5 text-xs border border-slate-200 rounded-md bg-slate-100 font-mono text-slate-500" />
                    </div>
                  </div>
                </div>

              </div>

              <!-- TAB 3: Storage & Mounts (HDFS) -->
              <div v-if="configTab === 'mounts' && selectedService?.name === 'HDFS'" class="space-y-4">
                
                <!-- Info Banner -->
                <div class="p-3 bg-blue-50/70 border border-blue-200/80 rounded-lg flex items-start gap-2.5">
                  <HardDrive class="w-4 h-4 text-blue-600 flex-shrink-0 mt-0.5" />
                  <div class="text-xs text-blue-900 leading-relaxed">
                    <span class="font-semibold">HDFS Storage Architecture:</span> Configure where NameNode metadata and DataNode raw block replicas are persisted, and mount local host directories for direct file ingestion.
                  </div>
                </div>

                <!-- 1. HDFS Core Storage Driver (Volume vs Bind Mount) -->
                <div class="space-y-3 bg-slate-50/70 p-3.5 rounded-lg border border-slate-200/80">
                  <div class="flex items-center justify-between">
                    <label class="block text-xs font-semibold text-slate-700 uppercase tracking-wide">Storage Backend</label>
                    <span class="text-[10px] text-slate-400">Cluster data persistence</span>
                  </div>

                  <!-- Radio Selector -->
                  <div class="grid grid-cols-2 gap-3">
                    <label
                      :class="[
                        'flex items-start gap-2.5 p-3 rounded-lg border cursor-pointer transition-all',
                        serviceConfigs.HDFS.mounts.storageType === 'volume'
                          ? 'bg-blue-50/50 border-blue-500 shadow-sm'
                          : 'bg-white border-slate-200 hover:bg-slate-50'
                      ]"
                    >
                      <input
                        type="radio"
                        v-model="serviceConfigs.HDFS.mounts.storageType"
                        value="volume"
                        class="mt-0.5 text-blue-600 focus:ring-blue-500 cursor-pointer"
                      />
                      <div>
                        <div class="text-xs font-bold text-slate-800">Docker Named Volume</div>
                        <div class="text-[11px] text-slate-500 mt-0.5 leading-snug">Managed by Docker engine. Safe isolation and zero permission conflicts on host.</div>
                      </div>
                    </label>

                    <label
                      :class="[
                        'flex items-start gap-2.5 p-3 rounded-lg border cursor-pointer transition-all',
                        serviceConfigs.HDFS.mounts.storageType === 'bind'
                          ? 'bg-blue-50/50 border-blue-500 shadow-sm'
                          : 'bg-white border-slate-200 hover:bg-slate-50'
                      ]"
                    >
                      <input
                        type="radio"
                        v-model="serviceConfigs.HDFS.mounts.storageType"
                        value="bind"
                        class="mt-0.5 text-blue-600 focus:ring-blue-500 cursor-pointer"
                      />
                      <div>
                        <div class="text-xs font-bold text-slate-800">Host Bind Directory</div>
                        <div class="text-[11px] text-slate-500 mt-0.5 leading-snug">Store NameNode &amp; DataNodes directly in custom host folders with file explorer.</div>
                      </div>
                    </label>
                  </div>

                  <!-- Volume Mode Display -->
                  <div v-if="serviceConfigs.HDFS.mounts.storageType === 'volume'" class="p-3 bg-white border border-slate-200 rounded-lg space-y-2">
                    <div class="flex items-center justify-between text-xs">
                      <span class="text-slate-600 font-medium">NameNode Volume:</span>
                      <span class="font-mono text-[11px] bg-slate-100 text-slate-700 px-2 py-0.5 rounded border border-slate-200">
                        {{ serviceConfigs.HDFS.mounts.nameNodeVolume }} &rarr; /hadoop/dfs/name
                      </span>
                    </div>
                    <div class="flex items-center justify-between text-xs">
                      <span class="text-slate-600 font-medium">DataNode Volume:</span>
                      <span class="font-mono text-[11px] bg-slate-100 text-slate-700 px-2 py-0.5 rounded border border-slate-200">
                        {{ serviceConfigs.HDFS.mounts.dataNodeVolume }} &rarr; /hadoop/dfs/data
                      </span>
                    </div>
                  </div>

                  <!-- Bind Mount Mode Inputs with Explorer Button -->
                  <div v-else class="space-y-3 p-3 bg-white border border-slate-200 rounded-lg">
                    <!-- NameNode Host Path -->
                    <div>
                      <label class="block text-[11px] font-semibold text-slate-700 mb-1">
                        NameNode Host Directory <span class="text-slate-400 font-normal">(&rarr; /hadoop/dfs/name)</span>
                      </label>
                      <div class="flex items-center gap-2">
                        <input
                          v-model="serviceConfigs.HDFS.mounts.nameNodeHostPath"
                          type="text"
                          class="flex-1 px-3 py-1.5 text-xs font-mono border border-slate-200 rounded-md bg-slate-50 text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-blue-500"
                          placeholder="/home/user/.deloc/hdfs/namenode"
                        />
                        <button
                          type="button"
                          @click="chooseDirectory(dir => serviceConfigs.HDFS.mounts.nameNodeHostPath = dir)"
                          class="px-2.5 py-1.5 text-xs font-semibold text-slate-700 bg-slate-100 hover:bg-slate-200 border border-slate-300 rounded-md transition-colors flex items-center gap-1.5 shadow-sm cursor-pointer"
                          title="Open File Explorer"
                        >
                          <FolderOpen class="w-3.5 h-3.5 text-blue-600" />
                          <span>Browse</span>
                        </button>
                      </div>
                    </div>

                    <!-- DataNode Host Path -->
                    <div>
                      <label class="block text-[11px] font-semibold text-slate-700 mb-1">
                        DataNode Host Directory <span class="text-slate-400 font-normal">(&rarr; /hadoop/dfs/data)</span>
                      </label>
                      <div class="flex items-center gap-2">
                        <input
                          v-model="serviceConfigs.HDFS.mounts.dataNodeHostPath"
                          type="text"
                          class="flex-1 px-3 py-1.5 text-xs font-mono border border-slate-200 rounded-md bg-slate-50 text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-blue-500"
                          placeholder="/home/user/.deloc/hdfs/datanode"
                        />
                        <button
                          type="button"
                          @click="chooseDirectory(dir => serviceConfigs.HDFS.mounts.dataNodeHostPath = dir)"
                          class="px-2.5 py-1.5 text-xs font-semibold text-slate-700 bg-slate-100 hover:bg-slate-200 border border-slate-300 rounded-md transition-colors flex items-center gap-1.5 shadow-sm cursor-pointer"
                          title="Open File Explorer"
                        >
                          <FolderOpen class="w-3.5 h-3.5 text-blue-600" />
                          <span>Browse</span>
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- 2. Host Shared Ingestion Directory (File Explorer Pipeline) -->
                <div class="space-y-3 bg-slate-50/70 p-3.5 rounded-lg border border-slate-200/80">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-xs font-semibold text-slate-700 uppercase tracking-wide">Host Shared Ingestion Mount</label>
                      <p class="text-[11px] text-slate-500 mt-0.5">Mount a host folder to easily ingest datasets into HDFS via <code>hdfs dfs -put</code>.</p>
                    </div>
                    <!-- Toggle Switch -->
                    <label class="relative inline-flex items-center cursor-pointer">
                      <input type="checkbox" v-model="serviceConfigs.HDFS.mounts.enableHostIngest" class="sr-only peer" />
                      <div class="w-9 h-5 bg-slate-300 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600"></div>
                    </label>
                  </div>

                  <div v-if="serviceConfigs.HDFS.mounts.enableHostIngest" class="p-3 bg-white border border-slate-200 rounded-lg space-y-3">
                    <!-- Host Path Picker -->
                    <div>
                      <label class="block text-[11px] font-semibold text-slate-700 mb-1">Host Directory Path</label>
                      <div class="flex items-center gap-2">
                        <input
                          v-model="serviceConfigs.HDFS.mounts.hostIngestPath"
                          type="text"
                          class="flex-1 px-3 py-1.5 text-xs font-mono border border-slate-200 rounded-md bg-slate-50 text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-blue-500"
                          placeholder="/home/user/my_datasets"
                        />
                        <button
                          type="button"
                          @click="chooseDirectory(dir => serviceConfigs.HDFS.mounts.hostIngestPath = dir)"
                          class="px-2.5 py-1.5 text-xs font-semibold text-slate-700 bg-slate-100 hover:bg-slate-200 border border-slate-300 rounded-md transition-colors flex items-center gap-1.5 shadow-sm cursor-pointer"
                          title="Open File Explorer"
                        >
                          <FolderOpen class="w-3.5 h-3.5 text-blue-600" />
                          <span>Browse</span>
                        </button>
                      </div>
                    </div>

                    <!-- Container Target & Mode -->
                    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
                      <div>
                        <label class="block text-[11px] font-medium text-slate-600 mb-1">Container Mount Target</label>
                        <input
                          v-model="serviceConfigs.HDFS.mounts.containerIngestPath"
                          type="text"
                          class="w-full px-3 py-1.5 text-xs font-mono border border-slate-200 rounded-md bg-slate-50 text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-blue-500"
                          placeholder="/mnt/host_data"
                        />
                      </div>
                      <div>
                        <label class="block text-[11px] font-medium text-slate-600 mb-1">Access Permissions</label>
                        <div class="flex items-center gap-2">
                          <label class="flex items-center gap-1.5 text-xs text-slate-700 cursor-pointer">
                            <input
                              type="radio"
                              :value="false"
                              v-model="serviceConfigs.HDFS.mounts.ingestReadOnly"
                              class="text-blue-600 focus:ring-blue-500 cursor-pointer"
                            />
                            <span>Read / Write</span>
                          </label>
                          <label class="flex items-center gap-1.5 text-xs text-slate-700 cursor-pointer ml-3">
                            <input
                              type="radio"
                              :value="true"
                              v-model="serviceConfigs.HDFS.mounts.ingestReadOnly"
                              class="text-blue-600 focus:ring-blue-500 cursor-pointer"
                            />
                            <span>Read-Only</span>
                          </label>
                        </div>
                      </div>
                    </div>

                    <div class="text-[11px] text-slate-500 bg-slate-50 p-2 rounded border border-slate-200/60 flex items-center gap-1.5">
                      <span class="font-mono text-[10px] bg-slate-200 px-1 py-0.5 rounded text-slate-700">hdfs dfs -put /mnt/host_data/filename.csv /user/data/</span>
                    </div>
                  </div>
                </div>

                <!-- 3. Custom Hadoop XML Config Overrides -->
                <div class="space-y-3 bg-slate-50/70 p-3.5 rounded-lg border border-slate-200/80">
                  <div class="flex items-center justify-between">
                    <div>
                      <label class="block text-xs font-semibold text-slate-700 uppercase tracking-wide">Custom Hadoop XML Overrides</label>
                      <p class="text-[11px] text-slate-500 mt-0.5">Mount a host folder containing custom <code>core-site.xml</code> or <code>hdfs-site.xml</code>.</p>
                    </div>
                    <label class="relative inline-flex items-center cursor-pointer">
                      <input type="checkbox" v-model="serviceConfigs.HDFS.mounts.enableCustomConf" class="sr-only peer" />
                      <div class="w-9 h-5 bg-slate-300 peer-focus:outline-none rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-slate-300 after:border after:rounded-full after:h-4 after:w-4 after:transition-all peer-checked:bg-blue-600"></div>
                    </label>
                  </div>

                  <div v-if="serviceConfigs.HDFS.mounts.enableCustomConf" class="p-3 bg-white border border-slate-200 rounded-lg">
                    <label class="block text-[11px] font-semibold text-slate-700 mb-1">Host Config Directory</label>
                    <div class="flex items-center gap-2">
                      <input
                        v-model="serviceConfigs.HDFS.mounts.customConfPath"
                        type="text"
                        class="flex-1 px-3 py-1.5 text-xs font-mono border border-slate-200 rounded-md bg-slate-50 text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-blue-500"
                        placeholder="/path/to/custom/hadoop/conf"
                      />
                      <button
                        type="button"
                        @click="chooseDirectory(dir => serviceConfigs.HDFS.mounts.customConfPath = dir)"
                        class="px-2.5 py-1.5 text-xs font-semibold text-slate-700 bg-slate-100 hover:bg-slate-200 border border-slate-300 rounded-md transition-colors flex items-center gap-1.5 shadow-sm cursor-pointer"
                        title="Open File Explorer"
                      >
                        <FolderOpen class="w-3.5 h-3.5 text-blue-600" />
                        <span>Browse</span>
                      </button>
                    </div>
                    <span class="text-[10px] text-slate-400 mt-1 block">Mounted into <code>/opt/hadoop/etc/hadoop/custom</code></span>
                  </div>
                </div>

              </div>
            </div>

            <!-- Modal Footer -->
            <div class="flex items-center justify-end gap-2 px-5 py-3 bg-slate-50 border-t border-slate-100">
              <button
                @click="showConfigModal = false"
                class="px-4 py-1.5 text-xs font-semibold text-slate-600 bg-white border border-slate-300 rounded-md hover:bg-slate-100 transition-colors"
              >
                Cancel
              </button>
              <button
                @click="applyConfig"
                class="px-4 py-1.5 text-xs font-semibold text-white bg-blue-600 hover:bg-blue-700 rounded-md transition-colors shadow-sm"
              >
                Apply
              </button>
            </div>

          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- ── Service Details & Inspection Modal ── -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="showDetailsModal && detailsService"
          class="fixed inset-0 z-[200] flex items-center justify-center bg-black/40 backdrop-blur-[2px] p-4"
          @click.self="showDetailsModal = false"
        >
          <div class="bg-white rounded-xl shadow-2xl border border-slate-200 w-[640px] max-w-[95vw] flex flex-col overflow-hidden max-h-[88vh]">

            <!-- Modal Header -->
            <div class="flex items-center justify-between px-5 py-4 border-b border-slate-100 bg-slate-50">
              <div class="flex items-center gap-3">
                <ServiceIcon :name="detailsService.name" class="w-8 h-8 drop-shadow-sm flex-shrink-0" />
                <div>
                  <div class="flex items-center gap-2">
                    <h3 class="font-bold text-slate-800 text-base leading-tight">{{ detailsService.name }} — Inspect &amp; Connect</h3>
                    <span class="text-[10px] font-mono bg-slate-200/80 text-slate-600 px-1.5 py-0.5 rounded font-medium">
                      {{ detailsService.version }}
                    </span>
                    <span
                      :class="[
                        'inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-semibold border',
                        detailsService.status === 'Running'
                          ? 'bg-emerald-50 border-emerald-300 text-emerald-700'
                          : 'bg-slate-100 border-slate-200 text-slate-500'
                      ]"
                    >
                      <span
                        :class="[
                          'w-1.5 h-1.5 rounded-full',
                          detailsService.status === 'Running' ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'
                        ]"
                      ></span>
                      {{ detailsService.status }}
                    </span>
                  </div>
                  <p class="text-xs text-slate-500 mt-0.5">{{ detailsService.description }}</p>
                </div>
              </div>
              <button
                @click="showDetailsModal = false"
                class="text-slate-400 hover:text-slate-700 transition-colors p-1.5 rounded-lg hover:bg-slate-100 cursor-pointer"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Terminal Exec Action Banner -->
            <div class="px-5 py-3 bg-slate-900 text-slate-200 border-b border-slate-800">
              <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-2 min-w-0 flex-1">
                  <Terminal class="w-4 h-4 text-emerald-400 flex-shrink-0" />
                  <code class="text-xs font-mono text-emerald-300 truncate">
                    docker exec -it {{ detailsService.containerName }} /bin/bash
                  </code>
                </div>
                <div class="flex items-center gap-2 flex-shrink-0">
                  <button
                    @click="copyEndpoint('docker exec -it ' + detailsService.containerName + ' /bin/bash', 'modal-exec')"
                    class="px-2.5 py-1 text-[11px] bg-slate-800 hover:bg-slate-700 text-slate-300 rounded font-medium transition-colors flex items-center gap-1 border border-slate-700 cursor-pointer"
                    title="Copy shell command"
                  >
                    <Check v-if="copiedKey === 'modal-exec'" class="w-3 h-3 text-emerald-400" />
                    <Copy v-else class="w-3 h-3" />
                    <span>{{ copiedKey === 'modal-exec' ? 'Copied' : 'Copy' }}</span>
                  </button>
                  <button
                    @click="launchTerminal(detailsService)"
                    :disabled="isLaunchingTerminal"
                    class="px-3 py-1 text-[11px] bg-emerald-600 hover:bg-emerald-500 text-white rounded font-semibold transition-all shadow-sm flex items-center gap-1.5 active:scale-95 disabled:opacity-50 cursor-pointer"
                  >
                    <Terminal class="w-3 h-3" />
                    <span>Open Terminal</span>
                  </button>
                </div>
              </div>
              <!-- Feedback status -->
              <div v-if="terminalStatus" class="mt-2 text-[11px] text-emerald-400 font-mono flex items-center gap-1">
                <span>✓ {{ terminalStatus }}</span>
              </div>
              <div v-else-if="detailsService.status === 'Stopped'" class="mt-1 text-[10px] text-amber-400/90 font-mono">
                Note: Container is currently stopped. Start container to exec into shell.
              </div>
            </div>

            <!-- Modal Content / Body -->
            <div class="px-5 py-4 space-y-4 overflow-y-auto max-h-[60vh]">
              
              <!-- Container Specifications -->
              <div>
                <div class="text-xs font-semibold text-slate-700 uppercase tracking-wide mb-2">Container Specs</div>
                <div class="grid grid-cols-2 gap-2 text-xs">
                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Container Name</div>
                    <div class="font-mono font-medium text-slate-800 text-xs mt-0.5 truncate flex items-center justify-between">
                      <span>{{ detailsService.containerName }}</span>
                      <button
                        @click="copyEndpoint(detailsService.containerName, 'name-copy')"
                        class="text-slate-400 hover:text-slate-600 p-0.5 cursor-pointer"
                        title="Copy container name"
                      >
                        <Check v-if="copiedKey === 'name-copy'" class="w-2.5 h-2.5 text-emerald-600" />
                        <Copy v-else class="w-2.5 h-2.5" />
                      </button>
                    </div>
                  </div>

                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Docker Image</div>
                    <div class="font-mono font-medium text-slate-800 text-xs mt-0.5 truncate">
                      {{ detailsService.repos?.[0] }}:{{ detailsService.defaultTag }}
                    </div>
                  </div>

                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Network</div>
                    <div class="font-mono text-slate-700 text-xs mt-0.5">{{ detailsService.network || 'deloc-net (bridge)' }}</div>
                  </div>

                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Process Architecture</div>
                    <div class="font-mono text-slate-700 text-xs mt-0.5">linux / amd64</div>
                  </div>
                </div>
              </div>

              <!-- Database Credentials & Connection -->
              <div v-if="detailsService.name === 'PostgreSQL' || detailsService.name === 'MongoDB' || detailsService.database">
                <div class="text-xs font-semibold text-slate-700 uppercase tracking-wide mb-2 flex items-center gap-1.5">
                  <Database class="w-3.5 h-3.5 text-blue-600" />
                  <span>Database &amp; Credentials</span>
                </div>
                <div class="grid grid-cols-3 gap-2 text-xs mb-2">
                  <!-- Default Database -->
                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Default Database</div>
                    <div class="font-mono font-bold text-slate-800 text-xs mt-0.5 truncate flex items-center justify-between">
                      <span>{{ detailsService.database || 'deloc_db' }}</span>
                      <button
                        @click="copyEndpoint(detailsService.database || 'deloc_db', 'db-copy')"
                        class="text-slate-400 hover:text-slate-600 p-0.5 cursor-pointer"
                        title="Copy database name"
                      >
                        <Check v-if="copiedKey === 'db-copy'" class="w-2.5 h-2.5 text-emerald-600" />
                        <Copy v-else class="w-2.5 h-2.5" />
                      </button>
                    </div>
                  </div>

                  <!-- Username -->
                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Username</div>
                    <div class="font-mono font-bold text-slate-800 text-xs mt-0.5 truncate flex items-center justify-between">
                      <span>{{ detailsService.user || (detailsService.name === 'MongoDB' ? 'mongo' : 'postgres') }}</span>
                      <button
                        @click="copyEndpoint(detailsService.user || (detailsService.name === 'MongoDB' ? 'mongo' : 'postgres'), 'user-copy')"
                        class="text-slate-400 hover:text-slate-600 p-0.5 cursor-pointer"
                        title="Copy username"
                      >
                        <Check v-if="copiedKey === 'user-copy'" class="w-2.5 h-2.5 text-emerald-600" />
                        <Copy v-else class="w-2.5 h-2.5" />
                      </button>
                    </div>
                  </div>

                  <!-- Password -->
                  <div class="bg-slate-50 p-2.5 rounded-lg border border-slate-200/80">
                    <div class="text-[10px] font-medium text-slate-400 uppercase">Password</div>
                    <div class="font-mono font-bold text-slate-800 text-xs mt-0.5 truncate flex items-center justify-between">
                      <span>{{ showPassword ? (detailsService.password || (detailsService.name === 'MongoDB' ? 'mongo' : 'postgres')) : '••••••••' }}</span>
                      <div class="flex items-center gap-1">
                        <button
                          @click="showPassword = !showPassword"
                          class="text-slate-400 hover:text-slate-600 p-0.5 cursor-pointer"
                          :title="showPassword ? 'Hide password' : 'Show password'"
                        >
                          <EyeOff v-if="showPassword" class="w-2.5 h-2.5" />
                          <Eye v-else class="w-2.5 h-2.5" />
                        </button>
                        <button
                          @click="copyEndpoint(detailsService.password || (detailsService.name === 'MongoDB' ? 'mongo' : 'postgres'), 'pw-copy')"
                          class="text-slate-400 hover:text-slate-600 p-0.5 cursor-pointer"
                          title="Copy password"
                        >
                          <Check v-if="copiedKey === 'pw-copy'" class="w-2.5 h-2.5 text-emerald-600" />
                          <Copy v-else class="w-2.5 h-2.5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Connection String -->
                <div class="p-2 rounded bg-slate-50 border border-slate-200/80 font-mono text-[11px] text-slate-700 flex items-center justify-between">
                  <span class="truncate">{{ getConnectionUri(detailsService) }}</span>
                  <button
                    @click="copyEndpoint(getConnectionUri(detailsService), 'conn-copy')"
                    class="px-2 py-0.5 text-[10px] bg-white hover:bg-slate-100 text-slate-600 rounded border border-slate-200 flex items-center gap-1 cursor-pointer shrink-0 ml-2"
                    title="Copy connection string"
                  >
                    <Check v-if="copiedKey === 'conn-copy'" class="w-2.5 h-2.5 text-emerald-600" />
                    <Copy v-else class="w-2.5 h-2.5" />
                    <span>{{ copiedKey === 'conn-copy' ? 'Copied' : 'Copy URI' }}</span>
                  </button>
                </div>
              </div>

              <!-- Endpoints & Ports -->
              <div>
                <div class="text-xs font-semibold text-slate-700 uppercase tracking-wide mb-2 flex items-center justify-between">
                  <span>Endpoints &amp; Ports</span>
                  <span class="text-[10px] font-mono text-slate-400 normal-case">{{ detailsService.endpoints?.length || 0 }} mapped</span>
                </div>
                <div class="space-y-1.5">
                  <div
                    v-for="(ep, idx) in detailsService.endpoints"
                    :key="idx"
                    class="flex items-center justify-between p-2 rounded-lg bg-slate-50 border border-slate-200 text-xs"
                  >
                    <div class="flex items-center gap-2 min-w-0">
                      <span
                        :class="[
                          'text-[9px] font-bold uppercase px-1.5 py-0.5 rounded leading-none font-mono',
                          ep.type === 'http' ? 'bg-blue-100 text-blue-700' : 'bg-purple-100 text-purple-700'
                        ]"
                      >
                        {{ ep.type }}
                      </span>
                      <div>
                        <div class="font-medium text-slate-800">{{ ep.label }}</div>
                        <div class="font-mono text-[11px] text-slate-500">{{ ep.url }}</div>
                      </div>
                    </div>
                    <div class="flex items-center gap-1.5">
                      <button
                        v-if="ep.type === 'http'"
                        @click="openEndpoint(ep.url)"
                        class="px-2 py-1 text-xs bg-white hover:bg-blue-50 border border-slate-200 hover:border-blue-300 text-blue-600 rounded font-medium flex items-center gap-1 transition-colors cursor-pointer"
                      >
                        <ExternalLink class="w-3 h-3" />
                        <span>Open</span>
                      </button>
                      <button
                        @click="copyEndpoint(ep.url, 'modal-ep-' + idx)"
                        class="px-2 py-1 text-xs bg-white hover:bg-slate-100 border border-slate-200 text-slate-600 rounded font-medium flex items-center gap-1 transition-colors cursor-pointer"
                      >
                        <Check v-if="copiedKey === ('modal-ep-' + idx)" class="w-3 h-3 text-emerald-600" />
                        <Copy v-else class="w-3 h-3" />
                        <span>{{ copiedKey === ('modal-ep-' + idx) ? 'Copied' : 'Copy' }}</span>
                      </button>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Storage & Volume Mounts -->
              <div v-if="detailsService.volumes?.length">
                <div class="text-xs font-semibold text-slate-700 uppercase tracking-wide mb-2 flex items-center gap-1.5">
                  <HardDrive class="w-3.5 h-3.5 text-slate-500" />
                  <span>Volume Mounts</span>
                </div>
                <div class="space-y-1">
                  <div
                    v-for="(vol, idx) in detailsService.volumes"
                    :key="idx"
                    class="p-2 rounded bg-slate-50 border border-slate-200/80 font-mono text-[11px] text-slate-700 flex items-center justify-between"
                  >
                    <span>{{ vol }}</span>
                    <button
                      @click="copyEndpoint(vol, 'vol-' + idx)"
                      class="text-slate-400 hover:text-slate-600 cursor-pointer"
                      title="Copy mount"
                    >
                      <Check v-if="copiedKey === ('vol-' + idx)" class="w-2.5 h-2.5 text-emerald-600" />
                      <Copy v-else class="w-2.5 h-2.5" />
                    </button>
                  </div>
                </div>
              </div>

              <!-- Environment Variables -->
              <div v-if="detailsService.environment?.length">
                <div class="text-xs font-semibold text-slate-700 uppercase tracking-wide mb-2">Environment Configuration</div>
                <div class="p-2.5 rounded-lg bg-slate-900 border border-slate-800 text-[11px] font-mono text-emerald-400 space-y-1 max-h-36 overflow-y-auto">
                  <div v-for="(env, idx) in detailsService.environment" :key="idx" class="truncate">
                    <span class="text-slate-400">$ </span>{{ env }}
                  </div>
                </div>
              </div>

            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- ── Service Not Running Modal ── -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="showNotRunningModal && notRunningService"
          class="fixed inset-0 z-[210] flex items-center justify-center bg-black/40 backdrop-blur-[2px] p-4"
          @click.self="showNotRunningModal = false"
        >
          <div class="bg-white rounded-xl shadow-2xl border border-slate-200 w-[420px] max-w-[95vw] flex flex-col overflow-hidden">
            <!-- Header -->
            <div class="flex items-center justify-between px-5 py-3.5 border-b border-slate-100 bg-slate-50">
              <div class="flex items-center gap-2.5">
                <ServiceIcon :name="notRunningService.name" class="w-6 h-6 drop-shadow-sm flex-shrink-0" />
                <span class="font-bold text-slate-800 text-sm tracking-tight">{{ notRunningService.name }}</span>
              </div>
              <button
                @click="showNotRunningModal = false"
                class="text-slate-400 hover:text-slate-700 transition-colors p-1 rounded hover:bg-slate-100 cursor-pointer"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Body -->
            <div class="p-6 text-center flex flex-col items-center">
              <div class="w-12 h-12 rounded-full bg-amber-50 border border-amber-200 text-amber-500 flex items-center justify-center mb-3.5 shadow-sm">
                <CircleAlert class="w-6 h-6" />
              </div>
              <h3 class="text-base font-bold text-slate-800 mb-1.5">Service is not running</h3>
              <p class="text-xs text-slate-500 leading-relaxed max-w-xs">
                <span class="font-semibold text-slate-700">{{ notRunningService.name }}</span> is currently stopped. Please start the service to view endpoints, inspect container details, or launch a terminal.
              </p>
            </div>

            <!-- Footer -->
            <div class="flex items-center justify-end gap-2 px-5 py-3 bg-slate-50 border-t border-slate-100">
              <button
                @click="showNotRunningModal = false"
                class="px-3.5 py-1.5 text-xs font-semibold text-slate-600 bg-white border border-slate-300 rounded hover:bg-slate-100 transition-colors cursor-pointer"
              >
                Close
              </button>
              <button
                @click="startAndOpenDetails(notRunningService)"
                class="flex items-center gap-1.5 px-3.5 py-1.5 text-xs font-semibold text-white bg-emerald-600 hover:bg-emerald-700 rounded transition-colors shadow-sm cursor-pointer"
              >
                <Play class="w-3 h-3" fill="currentColor" />
                <span>Start Service</span>
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- ── Service Error Modal ── -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="serviceErrorModal.isOpen"
          class="fixed inset-0 z-[220] flex items-center justify-center bg-black/50 backdrop-blur-[2px] p-4 select-none"
          @click.self="serviceErrorModal.isOpen = false"
        >
          <div class="bg-white rounded-xl shadow-2xl border border-rose-200 w-[480px] max-w-[95vw] flex flex-col overflow-hidden">
            <!-- Header -->
            <div class="flex items-center justify-between px-5 py-3.5 border-b border-rose-100 bg-rose-50/60">
              <div class="flex items-center gap-2.5">
                <div class="w-6 h-6 rounded-full bg-rose-100 text-rose-600 flex items-center justify-center">
                  <CircleAlert class="w-4 h-4" />
                </div>
                <span class="font-bold text-slate-800 text-sm tracking-tight">{{ serviceErrorModal.title }}</span>
              </div>
              <button
                @click="serviceErrorModal.isOpen = false"
                class="text-slate-400 hover:text-slate-700 transition-colors p-1 rounded hover:bg-rose-100/60 cursor-pointer"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Body -->
            <div class="p-5 flex flex-col gap-3">
              <div class="p-3 rounded-lg bg-rose-50/60 border border-rose-200/80 text-xs text-rose-800 font-mono leading-relaxed break-words whitespace-pre-wrap max-h-48 overflow-y-auto">
                {{ serviceErrorModal.message }}
              </div>
              <p class="text-xs text-slate-500 leading-relaxed">
                Please resolve the container or port conflict, or update your port in the Configuration Center to proceed.
              </p>
            </div>

            <!-- Footer -->
            <div class="flex items-center justify-end px-5 py-3 bg-slate-50 border-t border-slate-100">
              <button
                @click="serviceErrorModal.isOpen = false"
                class="px-4 py-1.5 text-xs font-semibold text-white bg-slate-800 hover:bg-slate-900 rounded transition-colors shadow-sm cursor-pointer"
              >
                Understood
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- ── Disable Service Modal ── -->
    <Teleport to="body">
      <Transition name="modal">
        <div
          v-if="disableModal.isOpen"
          class="fixed inset-0 z-[220] flex items-center justify-center bg-black/50 backdrop-blur-[2px] p-4 select-none"
          @click.self="!disableModal.isLoading && (disableModal.isOpen = false)"
        >
          <div class="bg-white rounded-xl shadow-2xl border border-rose-200 w-[440px] max-w-[95vw] flex flex-col overflow-hidden">
            <!-- Header -->
            <div class="flex items-center justify-between px-5 py-3.5 border-b border-rose-100 bg-rose-50/70">
              <div class="flex items-center gap-2.5">
                <div class="w-6 h-6 rounded-full bg-rose-100 text-rose-600 flex items-center justify-center">
                  <Trash2 class="w-3.5 h-3.5" />
                </div>
                <span class="font-bold text-slate-800 text-sm tracking-tight">Disable {{ disableModal.service?.name }} Service</span>
              </div>
              <button
                v-if="!disableModal.isLoading"
                @click="disableModal.isOpen = false"
                class="text-slate-400 hover:text-slate-700 transition-colors p-1 rounded hover:bg-rose-100/60 cursor-pointer"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Body -->
            <div class="p-5 flex flex-col gap-3.5">
              <p class="text-xs text-slate-600 leading-relaxed">
                Disabling will stop and permanently remove the Docker container
                <code class="px-1.5 py-0.5 rounded bg-slate-100 font-mono text-slate-800 text-[11px]">{{ disableModal.service?.containerName || 'deloc-postgres' }}</code>.
              </p>

              <div class="p-3 bg-amber-50/70 border border-amber-200/80 rounded-lg flex items-start gap-2 text-[11px] text-amber-800 leading-normal">
                <HardDrive class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
                <span>
                  <strong>Data Preservation:</strong> Your persistent database volume files stored in your Root Volume Path remain completely safe and intact.
                </span>
              </div>

              <!-- Delete Image Checkbox -->
              <label class="flex items-center gap-2.5 p-3 rounded-lg border border-slate-200 bg-slate-50/60 hover:bg-slate-50 cursor-pointer transition-colors">
                <input
                  type="checkbox"
                  v-model="disableModal.deleteImage"
                  :disabled="disableModal.isLoading"
                  class="w-4 h-4 rounded text-rose-600 accent-rose-600 cursor-pointer shrink-0"
                />
                <div class="flex flex-col">
                  <span class="text-xs font-semibold text-slate-700">Delete Docker Image</span>
                  <span class="text-[10.5px] text-slate-500">Remove <code class="font-mono text-slate-600">{{ disableModal.service?.config?.image || ((disableModal.service?.repos?.[0] || 'image') + ':' + (disableModal.service?.defaultTag || 'latest')) }}</code> to reclaim disk space</span>
                </div>
              </label>

              <!-- Error display if any -->
              <div v-if="disableModal.error" class="p-2.5 rounded bg-rose-50 border border-rose-200 text-xs text-rose-700 font-mono">
                {{ disableModal.error }}
              </div>
            </div>

            <!-- Footer -->
            <div class="flex items-center justify-end gap-2 px-5 py-3 bg-slate-50 border-t border-slate-100">
              <button
                type="button"
                @click="disableModal.isOpen = false"
                :disabled="disableModal.isLoading"
                class="px-3.5 py-1.5 text-xs font-medium text-slate-600 hover:text-slate-800 hover:bg-slate-200/70 rounded transition-colors cursor-pointer disabled:opacity-50"
              >
                Cancel
              </button>
              <button
                type="button"
                @click="confirmDisableService"
                :disabled="disableModal.isLoading"
                class="flex items-center gap-1.5 px-4 py-1.5 text-xs font-semibold text-white bg-rose-600 hover:bg-rose-700 active:bg-rose-800 rounded transition-colors shadow-sm cursor-pointer disabled:opacity-75"
              >
                <RefreshCw v-if="disableModal.isLoading" class="w-3 h-3 animate-spin" />
                <Trash2 v-else class="w-3 h-3" />
                <span>{{ disableModal.isLoading ? 'Tearing down...' : 'Disable & Teardown' }}</span>
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  Search, Layers, Play, Square, X, RefreshCw, ExternalLink, Copy, Check, Terminal, HardDrive, CircleAlert, SlidersHorizontal, Cpu, Folder, FolderOpen, Zap, Database, Key, Eye, EyeOff, Trash2
} from 'lucide-vue-next'
import ServiceIcon from './common/ServiceIcon.vue'
import {
  FetchDockerTags,
  OpenTerminal,
  SelectDirectory,
  IsServiceConfigured,
  GetServiceState,
  AutoConfigureService,
  SaveServiceState,
  StartService,
  StopService,
  GetAppSettings,
  DisableService
} from '../../wailsjs/go/bindings/Service.js'
import { BrowserOpenURL, ClipboardSetText, EventsOn } from '../../wailsjs/runtime/runtime.js'

const searchQuery = ref('')
const copiedKey = ref(null)

const servicesList = ref([
  /*
  {
    name: 'HDFS',
    version: 'v3.3.6',
    defaultTag: '3.3.6',
    status: 'Stopped',
    containerName: 'deloc-hdfs-namenode',
    network: 'deloc-net (bridge)',
    description: 'Distributed file system for big data storage.',
    repos: ['apache/hadoop', 'bde2020/hadoop-namenode'],
    volumes: ['deloc_hdfs_data:/hadoop/dfs/name'],
    environment: [
      'CLUSTER_NAME=deloc-hdfs',
      'CORE_CONF_fs_defaultFS=hdfs://deloc-hdfs-namenode:9000'
    ],
    endpoints: [
      { label: 'NameNode UI', port: 9870, url: 'http://localhost:9870', type: 'http' },
      { label: 'IPC / RPC', port: 9000, url: 'localhost:9000', type: 'tcp' }
    ]
  },
  */
  {
    name: 'PostgreSQL',
    version: 'v17',
    defaultTag: '17-alpine',
    status: 'Stopped',
    isConfigured: false,
    configType: 'auto',
    containerName: 'deloc-postgres',
    network: 'deloc-net (bridge)',
    description: 'Enterprise-grade relational database and analytical catalog.',
    repos: ['postgres', 'bitnami/postgresql'],
    volumes: ['~/.deloc/data/postgresql:/var/lib/postgresql/data'],
    environment: [
      'POSTGRES_USER=postgres',
      'POSTGRES_PASSWORD=postgres',
      'POSTGRES_DB=deloc_db'
    ],
    endpoints: [
      { label: 'PostgreSQL', port: 5432, url: 'localhost:5432', type: 'tcp' }
    ]
  },
  {
    name: 'MongoDB',
    version: 'v8.0',
    defaultTag: '8.0',
    status: 'Stopped',
    isConfigured: false,
    configType: 'auto',
    containerName: 'deloc-mongodb',
    network: 'deloc-net (bridge)',
    description: 'Document-oriented NoSQL database for JSON workloads and semi-structured analytics.',
    repos: ['mongo', 'bitnami/mongodb'],
    volumes: ['~/.deloc/data/mongodb:/data/db'],
    environment: [
      'MONGO_INITDB_ROOT_USERNAME=mongo',
      'MONGO_INITDB_ROOT_PASSWORD=mongo',
      'MONGO_INITDB_DATABASE=deloc_db'
    ],
    endpoints: [
      { label: 'MongoDB', port: 27017, url: 'localhost:27017', type: 'tcp' }
    ]
  }
  /*
  ,
  {
    name: 'Spark',
    version: 'v3.5.0',
    defaultTag: '3.5.0',
    status: 'Stopped',
    containerName: 'deloc-spark-master',
    network: 'deloc-net (bridge)',
    description: 'Unified analytics engine for large-scale data processing.',
    repos: ['apache/spark', 'bitnami/spark'],
    volumes: [
      'deloc_spark_apps:/opt/spark-apps',
      'deloc_spark_data:/opt/spark-data'
    ],
    environment: [
      'SPARK_MODE=master',
      'SPARK_RPC_AUTHENTICATION_ENABLED=no'
    ],
    endpoints: [
      { label: 'Master UI', port: 8080, url: 'http://localhost:8080', type: 'http' },
      { label: 'Spark RPC', port: 7077, url: 'spark://localhost:7077', type: 'tcp' }
    ]
  }
  */
])

const filteredServices = computed(() => {
  if (!searchQuery.value) return servicesList.value
  const q = searchQuery.value.toLowerCase()
  return servicesList.value.filter(s =>
    s.name.toLowerCase().includes(q) ||
    s.description.toLowerCase().includes(q)
  )
})

// ── Configure Modal State ──
const showConfigModal = ref(false)
const selectedService = ref(null)
const configTab = ref('resources')
const isConfiguring = ref(false)

async function checkServicesState() {
  for (const s of servicesList.value) {
    try {
      if (typeof GetServiceState === 'function') {
        const state = await GetServiceState(s.name.toLowerCase())
        if (state && state.configured) {
          s.isConfigured = true
          s.status = state.status || 'Stopped'
          s.configType = state.configType || 'auto'
          s.config = state.config || s.config
          if (state.database) s.database = state.database
          if (state.user) s.user = state.user
          if (state.config?.password) s.password = state.config.password
          if (state.config?.containerName) {
            s.containerName = state.config.containerName
          }
          if (state.config?.version) {
            s.version = `v${state.config.version}`
          }
          if (state.port && s.endpoints?.[0]) {
            s.endpoints[0].port = state.port
            s.endpoints[0].url = `localhost:${state.port}`
          }
          if (state.dataDir) {
            const mountTarget = s.name === 'MongoDB' ? '/data/db' : '/var/lib/postgresql/data'
            s.volumes = [`${state.dataDir}:${mountTarget}`]
          }
        } else {
          s.isConfigured = false
        }
      }
    } catch (err) {
      console.warn('Failed to fetch state for', s.name, err)
      s.isConfigured = false
    }
  }
}

const rootVolumeDir = ref('~/.deloc/data')

async function syncRootVolumeSettings() {
  try {
    if (typeof GetAppSettings === 'function') {
      const res = await GetAppSettings()
      if (res && res.rootVolumePath) {
        rootVolumeDir.value = res.rootVolumePath
        if (serviceConfigs.value.HDFS?.mounts) {
          serviceConfigs.value.HDFS.mounts.nameNodeHostPath = `${res.rootVolumePath}/hdfs/namenode`
          serviceConfigs.value.HDFS.mounts.dataNodeHostPath = `${res.rootVolumePath}/hdfs/datanode`
        }
      }
    }
  } catch (err) {
    console.warn('Failed to sync root volume settings:', err)
  }
}

onMounted(async () => {
  await syncRootVolumeSettings()
  await checkServicesState()
  if (typeof EventsOn === 'function') {
    EventsOn('settings:updated', (res) => {
      if (res && res.rootVolumePath) {
        rootVolumeDir.value = res.rootVolumePath
        if (serviceConfigs.value.HDFS?.mounts) {
          serviceConfigs.value.HDFS.mounts.nameNodeHostPath = `${res.rootVolumePath}/hdfs/namenode`
          serviceConfigs.value.HDFS.mounts.dataNodeHostPath = `${res.rootVolumePath}/hdfs/datanode`
        }
      }
    })
  }
})

async function handleAutoConfigure(service) {
  isConfiguring.value = true
  try {
    if (typeof AutoConfigureService === 'function') {
      const state = await AutoConfigureService(service.name)
      if (state && state.configured) {
        service.isConfigured = true
        service.status = state.status || 'Stopped'
        service.configType = state.configType || 'auto'
        service.config = state.config || service.config
        if (state.database) service.database = state.database
        if (state.user) service.user = state.user
        if (state.config?.password) service.password = state.config.password
        if (state.config?.containerName) {
          service.containerName = state.config.containerName
        }
        if (state.config?.version) {
          service.version = `v${state.config.version}`
        }
        if (state.port && service.endpoints?.[0]) {
          service.endpoints[0].port = state.port
          service.endpoints[0].url = `localhost:${state.port}`
        }
        if (state.dataDir) {
          const mountTarget = service.name === 'MongoDB' ? '/data/db' : '/var/lib/postgresql/data'
          service.volumes = [`${state.dataDir}:${mountTarget}`]
        }
      }
    } else {
      service.isConfigured = true
    }
  } catch (err) {
    console.error('Failed to auto configure service:', err)
  } finally {
    isConfiguring.value = false
  }
}

function handleManualConfigure(service) {
  openConfig(service)
}

const serviceConfigs = ref({
  HDFS: {
    dataNodes: 1,
    replicationFactor: 1,
    blockSize: '64MB',
    webhdfs: true,
    webhdfsCors: true,
    permissionsEnabled: false,
    jvmHeap: '1024M',
    trashInterval: 0,
    bootstrapDirs: {
      tmp: true,
      hiveWarehouse: true,
      sparkEvents: true,
    },
    mounts: {
      storageType: 'volume', // 'volume' or 'bind'
      nameNodeVolume: 'deloc_hdfs_namenode_data',
      dataNodeVolume: 'deloc_hdfs_datanode_data',
      nameNodeHostPath: '/home/koushik/.deloc/hdfs/namenode',
      dataNodeHostPath: '/home/koushik/.deloc/hdfs/datanode',
      enableHostIngest: true,
      hostIngestPath: '/home/koushik/datasets',
      containerIngestPath: '/mnt/host_data',
      ingestReadOnly: false,
      enableCustomConf: false,
      customConfPath: '',
    },
  },
  Spark: {
    workers: 1,
    iceberg: true,
    deltaLake: true,
    historyServer: true,
  },
  PostgreSQL: {
    dbName: 'deloc_db',
    password: 'postgres',
    enablePgvector: true,
    enablePostGIS: false,
  },
  MongoDB: {
    dbName: 'deloc_db',
    user: 'mongo',
    password: 'mongo',
    port: 27017,
  },
})

const selectedRepoChoice = ref('')
const customRepoInput = ref('')
const selectedTagChoice = ref('')
const availableTags = ref([])
const isLoadingTags = ref(false)
const fetchTagError = ref('')

const configForm = ref({
  fullImage: '',
  cpuCores: 1,
  memory: '512',
  memoryUnit: 'MB',
  dynamic: true,
})

// Active repository currently selected/targeted
const activeRepo = computed(() => {
  if (selectedRepoChoice.value === '__custom__') {
    return customRepoInput.value.trim() || 'custom-image'
  }
  return selectedRepoChoice.value
})

async function fetchTagsForRepo(repo) {
  if (!repo || repo === '__custom__') return
  isLoadingTags.value = true
  fetchTagError.value = ''
  try {
    let tags = []
    if (typeof FetchDockerTags === 'function') {
      tags = await FetchDockerTags(repo)
    }
    availableTags.value = Array.isArray(tags) ? tags : []

    // If current selected tag is not in fetched tags and not custom, default to first or keep
    if (availableTags.value.length > 0) {
      if (!availableTags.value.includes(selectedTagChoice.value)) {
        selectedTagChoice.value = availableTags.value.includes('latest') ? 'latest' : availableTags.value[0]
      }
    } else {
      if (!selectedTagChoice.value) {
        selectedTagChoice.value = 'latest'
      }
    }
    syncFullImage()
  } catch (err) {
    console.warn('Docker Hub tags fetch failed:', err)
    fetchTagError.value = err?.message || 'Could not reach Docker Hub.'
    if (availableTags.value.length === 0) {
      availableTags.value = ['latest']
      selectedTagChoice.value = 'latest'
    }
    syncFullImage()
  } finally {
    isLoadingTags.value = false
  }
}

function syncFullImage() {
  const repo = activeRepo.value
  const tag = selectedTagChoice.value === '__custom__' ? 'latest' : selectedTagChoice.value
  configForm.value.fullImage = `${repo}:${tag}`
}

function onRepoChoiceChange() {
  if (selectedRepoChoice.value === '__custom__') {
    if (!customRepoInput.value) {
      customRepoInput.value = 'my-repo'
    }
    syncFullImage()
  } else {
    fetchTagsForRepo(selectedRepoChoice.value)
  }
}

function onCustomRepoBlur() {
  const r = customRepoInput.value.trim()
  if (r) {
    fetchTagsForRepo(r)
  }
}

function onTagChoiceChange() {
  if (selectedTagChoice.value !== '__custom__') {
    syncFullImage()
  }
}

function onFullImageManualInput() {
  // If user freely edits the full image text, update choices to custom if they don't match
  const text = configForm.value.fullImage.trim()
  if (text.includes(':')) {
    const [r, t] = text.split(':')
    if (selectedService.value?.repos?.includes(r)) {
      selectedRepoChoice.value = r
    } else {
      selectedRepoChoice.value = '__custom__'
      customRepoInput.value = r
    }
    if (availableTags.value.includes(t)) {
      selectedTagChoice.value = t
    } else {
      selectedTagChoice.value = '__custom__'
    }
  }
}

const containerResourceBreakdown = computed(() => {
  if (!selectedService.value) return []

  const isDynamic = configForm.value.dynamic
  const totalCores = parseFloat(configForm.value.cpuCores) || 2
  const rawMem = parseFloat(configForm.value.memory) || (configForm.value.memoryUnit === 'GB' ? 2 : 1024)
  const totalMemMB = configForm.value.memoryUnit === 'GB' ? rawMem * 1024 : rawMem

  const fmtCpu = (cores) => {
    if (isDynamic) return 'Dynamic'
    const rounded = parseFloat(cores.toFixed(2))
    return `${rounded} Core${rounded > 1 ? 's' : ''}`
  }
  const fmtMem = (mb) => {
    if (isDynamic) return 'Dynamic'
    if (mb >= 1024) {
      const gb = mb / 1024
      return `${parseFloat(gb.toFixed(2))} GB`
    }
    return `${Math.round(mb)} MB`
  }

  const sName = selectedService.value.name
  const list = []

  if (sName === 'Spark') {
    const numWorkers = serviceConfigs.value.Spark?.workers || 1
    const hasHistory = serviceConfigs.value.Spark?.historyServer
    let availCpu = totalCores
    let availMem = totalMemMB
    let histCpu = 0
    let histMem = 0

    if (hasHistory) {
      histCpu = Math.min(0.25, availCpu * 0.1)
      histMem = Math.min(256, availMem * 0.1)
      availCpu = Math.max(0.5, availCpu - histCpu)
      availMem = Math.max(512, availMem - histMem)
    }

    const masterShare = 0.3
    const masterCpu = Math.max(0.5, availCpu * masterShare)
    const masterMem = Math.max(256, availMem * masterShare)
    const remCpu = Math.max(0.2, (availCpu - masterCpu) / numWorkers)
    const remMem = Math.max(256, (availMem - masterMem) / numWorkers)

    list.push({
      role: 'Spark Master',
      container: 'deloc-spark-master',
      cpu: fmtCpu(masterCpu),
      memory: fmtMem(masterMem),
      pct: isDynamic ? 'Dynamic' : `${Math.round((masterMem / totalMemMB) * 100)}%`
    })
    for (let i = 1; i <= numWorkers; i++) {
      list.push({
        role: `Worker ${i}`,
        container: `deloc-spark-worker-${i}`,
        cpu: fmtCpu(remCpu),
        memory: fmtMem(remMem),
        pct: isDynamic ? 'Dynamic' : `${Math.round((remMem / totalMemMB) * 100)}%`
      })
    }
    if (hasHistory) {
      list.push({
        role: 'History Server',
        container: 'deloc-spark-history',
        cpu: fmtCpu(histCpu),
        memory: fmtMem(histMem),
        pct: isDynamic ? 'Dynamic' : `${Math.round((histMem / totalMemMB) * 100)}%`
      })
    }
  } else if (sName === 'HDFS') {
    const numDN = serviceConfigs.value.HDFS?.dataNodes || 1
    const nnShare = 0.35
    const nnCpu = Math.max(0.5, totalCores * nnShare)
    const nnMem = Math.max(512, totalMemMB * nnShare)
    const dnCpu = Math.max(0.2, (totalCores - nnCpu) / numDN)
    const dnMem = Math.max(256, (totalMemMB - nnMem) / numDN)

    list.push({
      role: 'NameNode',
      container: 'deloc-hdfs-namenode',
      cpu: fmtCpu(nnCpu),
      memory: fmtMem(nnMem),
      pct: isDynamic ? 'Dynamic' : `${Math.round((nnMem / totalMemMB) * 100)}%`
    })
    for (let i = 1; i <= numDN; i++) {
      list.push({
        role: `DataNode ${i}`,
        container: `deloc-hdfs-datanode-${i}`,
        cpu: fmtCpu(dnCpu),
        memory: fmtMem(dnMem),
        pct: isDynamic ? 'Dynamic' : `${Math.round((dnMem / totalMemMB) * 100)}%`
      })
    }
  } else {
    // Single container service (PostgreSQL)
    list.push({
      role: selectedService.value.name,
      container: selectedService.value.containerName || `deloc-${selectedService.value.name.toLowerCase()}`,
      cpu: fmtCpu(totalCores),
      memory: fmtMem(totalMemMB),
      pct: isDynamic ? 'Dynamic' : '100%'
    })
  }

  return list
})

function openConfig(service) {
  selectedService.value = service
  fetchTagError.value = ''
  availableTags.value = []

  const initialRepo = service.repos?.[0] || service.name.toLowerCase()
  selectedRepoChoice.value = initialRepo
  customRepoInput.value = ''
  selectedTagChoice.value = service.defaultTag || 'latest'

  const defaultResources = {
    Spark: { cpu: 2, mem: '2', unit: 'GB' },
    HDFS: { cpu: 2, mem: '2', unit: 'GB' },
    PostgreSQL: { cpu: 1, mem: '1', unit: 'GB' },
    MongoDB: { cpu: 1, mem: '1', unit: 'GB' },
  }
  const res = defaultResources[service.name] || { cpu: 1, mem: '512', unit: 'MB' }

  configForm.value = {
    fullImage: `${initialRepo}:${selectedTagChoice.value}`,
    cpuCores: res.cpu,
    memory: res.mem,
    memoryUnit: res.unit,
    dynamic: true,
  }

  configTab.value = 'resources'
  showConfigModal.value = true
  fetchTagsForRepo(initialRepo)
}

async function applyConfig() {
  if (selectedService.value) {
    const svc = selectedService.value
    const isMongo = svc.name === 'MongoDB'
    const port = isMongo ? (serviceConfigs.value.MongoDB?.port || 27017) : 5432
    const dbName = isMongo ? (serviceConfigs.value.MongoDB?.dbName || 'deloc_db') : (serviceConfigs.value.PostgreSQL?.dbName || 'deloc_db')
    const user = isMongo ? (serviceConfigs.value.MongoDB?.user || 'mongo') : 'postgres'
    const password = isMongo ? (serviceConfigs.value.MongoDB?.password || 'mongo') : (serviceConfigs.value.PostgreSQL?.password || 'postgres')
    const defaultImg = isMongo ? 'mongo:8.0' : 'postgres:17-alpine'
    const fullImage = configForm.value.fullImage || defaultImg
    const dataDir = `${rootVolumeDir.value}/${svc.name.toLowerCase()}`

    try {
      if (typeof SaveServiceState === 'function') {
        await SaveServiceState(svc.name, {
          configured: true,
          configType: 'manual',
          status: svc.status || 'Stopped',
          port,
          database: dbName,
          user,
          dataDir,
          config: {
            image: fullImage,
            containerName: svc.containerName || `deloc-${svc.name.toLowerCase()}`,
            password,
            cpuCores: configForm.value.cpuCores,
            memory: `${configForm.value.memory}${configForm.value.memoryUnit}`
          }
        })
      }
      svc.isConfigured = true
      svc.configType = 'manual'
      svc.database = dbName
      svc.user = user
      svc.password = password
      svc.config = { ...(svc.config || {}), image: fullImage, password }
      if (svc.endpoints?.[0]) {
        svc.endpoints[0].port = port
        svc.endpoints[0].url = `localhost:${port}`
      }
    } catch (err) {
      console.error('Failed to save service config:', err)
    }
  }
  showConfigModal.value = false
}

async function copyEndpoint(text, key) {
  try {
    if (typeof ClipboardSetText === 'function') {
      await ClipboardSetText(text)
    } else if (navigator.clipboard) {
      await navigator.clipboard.writeText(text)
    }
    copiedKey.value = key
    setTimeout(() => {
      if (copiedKey.value === key) {
        copiedKey.value = null
      }
    }, 1800)
  } catch (err) {
    console.error('Failed to copy endpoint:', err)
  }
}

function openEndpoint(url) {
  if (typeof BrowserOpenURL === 'function') {
    BrowserOpenURL(url)
  } else {
    window.open(url, '_blank')
  }
}

const isOperatingService = ref(false)
const serviceErrorModal = ref({
  isOpen: false,
  title: '',
  message: '',
  hint: ''
})

function showErrorDialog(title, message, hint = '') {
  serviceErrorModal.value = {
    isOpen: true,
    title,
    message,
    hint
  }
}

async function toggleService(service) {
  if (service.status === 'Starting' || service.status === 'Stopping') {
    return
  }

  isOperatingService.value = true
  const prevStatus = service.status

  if (prevStatus === 'Running') {
    service.status = 'Stopping'
    try {
      if (typeof StopService === 'function') {
        const res = await StopService(service.name)
        service.status = res?.status || 'Stopped'
      } else {
        service.status = 'Stopped'
      }
    } catch (err) {
      console.error('Failed to stop service:', err)
      service.status = prevStatus
      showErrorDialog('Stop Service Failed', err?.message || 'Unknown error occurred while stopping the service container.')
    } finally {
      isOperatingService.value = false
    }
  } else {
    // Starting the service: immediately transition card state to Starting
    service.status = 'Starting'
    try {
      if (typeof StartService === 'function') {
        const res = await StartService(service.name)
        if (res && res.status === 'Running') {
          service.status = 'Running'
          if (res.containerId) {
            service.containerName = res.config?.containerName || service.containerName
          }
        } else {
          throw new Error('Service did not reach running state in Docker')
        }
      } else {
        throw new Error('StartService backend binding not available')
      }
      if (typeof notRunningNotice !== 'undefined' && notRunningNotice.value && notRunningNotice.value[service.name]) {
        notRunningNotice.value[service.name] = false
      }
    } catch (err) {
      console.error('Failed to start service:', err)
      service.status = 'Stopped'
      showErrorDialog('Failed to Start ' + service.name, err?.message || 'Error occurred starting Docker container')
    } finally {
      isOperatingService.value = false
    }
  }
}

// ── Disable Service State & Handlers ──
const disableModal = ref({
  isOpen: false,
  service: null,
  deleteImage: false,
  isLoading: false,
  error: null
})

function openDisableModal(service) {
  disableModal.value = {
    isOpen: true,
    service: service,
    deleteImage: false,
    isLoading: false,
    error: null
  }
}

async function confirmDisableService() {
  const svc = disableModal.value.service
  if (!svc) return
  disableModal.value.isLoading = true
  disableModal.value.error = null

  try {
    if (typeof DisableService === 'function') {
      const state = await DisableService(svc.name, disableModal.value.deleteImage)
      if (state) {
        svc.isConfigured = false
        svc.status = state.status || 'Stopped'
        svc.containerName = ''
        svc.containerId = ''
      }
    } else {
      svc.isConfigured = false
      svc.status = 'Stopped'
    }
    disableModal.value.isOpen = false
  } catch (err) {
    console.error('Failed to disable service:', err)
    disableModal.value.error = err?.message || String(err)
  } finally {
    disableModal.value.isLoading = false
  }
}

// ── Service Details & Inspection State ──
const showDetailsModal = ref(false)
const detailsService = ref(null)
const showNotRunningModal = ref(false)
const notRunningService = ref(null)
const isLaunchingTerminal = ref(false)
const terminalStatus = ref('')
const showPassword = ref(false)

function handleDetailsClick(service) {
  if (service.status !== 'Running') {
    notRunningService.value = service
    showNotRunningModal.value = true
    return
  }
  openDetails(service)
}

async function startAndOpenDetails(service) {
  showNotRunningModal.value = false
  await toggleService(service)
  if (service.status === 'Running') {
    openDetails(service)
  }
}

function getConnectionUri(service) {
  if (!service) return ''
  const port = service.endpoints?.[0]?.port || (service.name === 'MongoDB' ? 27017 : 5432)
  const db = service.database || 'deloc_db'
  if (service.name === 'MongoDB') {
    const u = service.user || 'mongo'
    const p = service.password || 'mongo'
    return `mongodb://${u}:${p}@localhost:${port}/${db}?authSource=admin`
  }
  const u = service.user || 'postgres'
  const p = service.password || 'postgres'
  return `postgresql://${u}:${p}@localhost:${port}/${db}`
}

function openDetails(service) {
  detailsService.value = service
  terminalStatus.value = ''
  showPassword.value = false
  if (!detailsService.value.database) detailsService.value.database = 'deloc_db'
  if (!detailsService.value.user) detailsService.value.user = service.name === 'MongoDB' ? 'mongo' : 'postgres'
  if (!detailsService.value.password) detailsService.value.password = service.name === 'MongoDB' ? 'mongo' : 'postgres'
  showDetailsModal.value = true
}

function openConfigFromDetails(service) {
  showDetailsModal.value = false
  openConfig(service)
}

async function launchTerminal(service) {
  if (!service || !service.containerName) return
  isLaunchingTerminal.value = true
  terminalStatus.value = ''
  try {
    if (typeof OpenTerminal === 'function') {
      await OpenTerminal(service.containerName)
      terminalStatus.value = `Terminal launched for ${service.containerName}`
      setTimeout(() => {
        if (terminalStatus.value.includes(service.containerName)) {
          terminalStatus.value = ''
        }
      }, 4000)
    } else {
      console.warn('OpenTerminal backend binding not available')
      terminalStatus.value = 'Terminal binding not available in web preview.'
    }
  } catch (err) {
    console.error('Failed to open terminal:', err)
    terminalStatus.value = err?.message || 'Could not launch terminal.'
  } finally {
    isLaunchingTerminal.value = false
  }
}

async function chooseDirectory(onSelect) {
  try {
    let chosen = ''
    if (typeof SelectDirectory === 'function') {
      chosen = await SelectDirectory('Select Directory')
    } else if (window?.go?.bindings?.Service?.SelectDirectory) {
      chosen = await window.go.bindings.Service.SelectDirectory('Select Directory')
    }
    if (chosen) {
      onSelect(chosen)
    }
  } catch (err) {
    console.warn('Could not open directory picker:', err)
  }
}
</script>

<style scoped>
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.15s ease;
}
.modal-enter-active .modal-box,
.modal-leave-active .modal-box {
  transition: transform 0.15s ease, opacity 0.15s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}

/* Custom sleek horizontal scrollbar for metadata tags */
.custom-meta-scroll::-webkit-scrollbar {
  height: 3.5px;
}
.custom-meta-scroll::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.03);
  border-radius: 4px;
}
.custom-meta-scroll::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.5);
  border-radius: 4px;
}
.custom-meta-scroll::-webkit-scrollbar-thumb:hover {
  background: rgba(100, 116, 139, 0.8);
}
</style>
