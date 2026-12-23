<template>
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="isOpen"
        class="fixed inset-0 z-[200] flex items-center justify-center bg-slate-900/55 backdrop-blur-[2px] p-4 select-none"
        @click.self="close"
      >
        <div
          class="relative bg-[#f4f6fa] text-slate-800 border border-slate-300/80 rounded-xl shadow-2xl flex flex-col overflow-hidden font-sans"
          :style="modalStyle"
        >

          <!-- Header -->
          <div
            @dblclick="toggleMaximize"
            class="px-5 py-3.5 bg-gradient-to-r from-[#0b1f3a] to-[#16325c] border-b border-slate-700/60 flex items-center justify-between flex-shrink-0"
          >
            <div class="flex items-center gap-3">
              <div class="w-8 h-8 rounded-lg bg-sky-400/15 text-sky-300 border border-sky-400/30 flex items-center justify-center">
                <SlidersHorizontal class="w-4 h-4" />
              </div>
              <div>
                <h2 class="text-sm font-bold text-white tracking-tight flex items-center gap-2">
                  Configuration Center
                  <span class="text-[10px] font-mono font-medium px-2 py-0.5 rounded-full bg-white/10 text-sky-200 border border-white/15">
                    config/{{ selectedFile }}
                  </span>
                </h2>
                <p class="text-[11px] text-slate-300/85 leading-none mt-1">
                  Inspect and configure DELoc services, networks, runtimes, and notebook specifications.
                </p>
              </div>
            </div>

            <div class="flex items-center gap-1">
              <button
                type="button"
                @click="toggleMaximize"
                class="w-7 h-7 rounded-lg hover:bg-white/10 text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
                :title="isMaximized ? 'Restore size' : 'Maximize window'"
              >
                <Minimize2 v-if="isMaximized" class="w-3.5 h-3.5" />
                <Maximize2 v-else class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                @click="close"
                class="w-7 h-7 rounded-lg hover:bg-white/10 text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
                title="Close Configuration Center"
              >
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Main Body -->
          <div class="flex-1 flex overflow-hidden">

            <!-- Left Sidebar -->
            <div class="w-44 bg-[#e5ecf5] border-r border-slate-300/90 flex flex-col p-2 space-y-1 overflow-y-auto flex-shrink-0">
              <button
                v-for="file in configFiles"
                :key="file.name"
                @click="selectFile(file.name)"
                :class="[
                  'w-full flex flex-col text-left px-3 py-2 rounded-lg text-xs transition-all cursor-pointer',
                  selectedFile === file.name
                    ? 'bg-[#0b1f3a] text-white shadow-sm font-semibold'
                    : 'text-slate-700 hover:bg-white/70 hover:text-[#0b1f3a] border border-transparent'
                ]"
              >
                <div class="flex items-center gap-2 text-[12px]">
                  <component
                    :is="getFileIcon(file.name)"
                    :class="['w-3.5 h-3.5 shrink-0', selectedFile === file.name ? 'text-sky-300' : 'text-slate-500']"
                  />
                  <span class="truncate">{{ formatFileTitle(file.name) }}</span>
                </div>
                <div
                  :class="[
                    'text-[10px] font-mono truncate mt-0.5 pl-5.5',
                    selectedFile === file.name ? 'text-sky-200/80' : 'text-slate-500'
                  ]"
                >
                  {{ file.name }}
                </div>
              </button>
            </div>

            <!-- Right Area -->
            <div class="flex-1 flex flex-col bg-[#f4f6fa] overflow-hidden">

              <!-- Toolbar -->
              <div class="px-4 py-2.5 bg-white border-b border-slate-200 flex items-center justify-between gap-3 flex-shrink-0">
                <div class="flex items-center gap-2.5 min-w-0">
                  <div class="inline-flex rounded-lg bg-slate-100 p-0.5 border border-slate-200">
                    <button
                      type="button"
                      @click="viewMode = 'visual'"
                      :class="[
                        'px-2.5 py-1 text-[11px] font-semibold rounded-md transition-all flex items-center gap-1.5 cursor-pointer',
                        viewMode === 'visual'
                          ? 'bg-white text-[#0b1f3a] shadow-sm'
                          : 'text-slate-500 hover:text-slate-800'
                      ]"
                    >
                      <LayoutList class="w-3.5 h-3.5" />
                      <span>Structured</span>
                    </button>
                    <button
                      type="button"
                      @click="viewMode = 'raw'"
                      :class="[
                        'px-2.5 py-1 text-[11px] font-semibold rounded-md transition-all flex items-center gap-1.5 cursor-pointer',
                        viewMode === 'raw'
                          ? 'bg-white text-[#0b1f3a] shadow-sm'
                          : 'text-slate-500 hover:text-slate-800'
                      ]"
                    >
                      <Code2 class="w-3.5 h-3.5" />
                      <span>Raw JSON</span>
                    </button>
                  </div>

                  <span
                    v-if="jsonError"
                    class="inline-flex items-center gap-1 text-[11px] font-medium text-rose-700 bg-rose-50 border border-rose-200 px-2 py-0.5 rounded-md"
                  >
                    <AlertCircle class="w-3 h-3 shrink-0" />
                    <span class="truncate max-w-[220px]">{{ jsonError }}</span>
                  </span>
                  <span
                    v-else-if="hasUnsavedChanges"
                    class="inline-flex items-center gap-1 text-[11px] font-semibold text-amber-700 bg-amber-50 border border-amber-200 px-2 py-0.5 rounded-md"
                  >
                    <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>
                    Unsaved changes
                  </span>
                  <span
                    v-else
                    class="inline-flex items-center gap-1 text-[11px] font-medium text-emerald-700 bg-emerald-50 border border-emerald-200 px-2 py-0.5 rounded-md"
                  >
                    <Check class="w-3 h-3" />
                    Synced
                  </span>
                </div>

                <div class="flex items-center gap-2">
                  <button
                    v-if="viewMode === 'visual' && topLevelCards.length > 1"
                    type="button"
                    @click="toggleAllCards"
                    class="px-2.5 py-1 text-[11px] bg-slate-50 hover:bg-slate-100 text-slate-600 rounded-md font-medium transition-colors border border-slate-200 cursor-pointer"
                  >
                    {{ allExpanded ? 'Collapse All' : 'Expand All' }}
                  </button>
                  <button
                    v-if="viewMode === 'raw'"
                    type="button"
                    @click="formatJson"
                    :disabled="!!jsonError"
                    class="px-2.5 py-1 text-[11px] bg-slate-50 hover:bg-slate-100 text-slate-700 rounded-md font-medium transition-colors border border-slate-200 flex items-center gap-1 cursor-pointer disabled:opacity-50"
                  >
                    <Code2 class="w-3 h-3" />
                    Format
                  </button>
                  <button
                    type="button"
                    @click="reloadCurrentFile"
                    class="p-1.5 text-slate-500 hover:text-slate-800 rounded-md hover:bg-slate-100 transition-colors cursor-pointer"
                    title="Reload from disk"
                  >
                    <RotateCcw class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    @click="handleSaveClick"
                    :disabled="!!jsonError || isSaving || !hasUnsavedChanges"
                    class="px-3.5 py-1.5 text-xs font-semibold bg-blue-600 hover:bg-blue-700 text-white rounded-md transition-all shadow-sm flex items-center gap-1.5 cursor-pointer disabled:opacity-45 disabled:cursor-not-allowed active:scale-95"
                  >
                    <Save class="w-3.5 h-3.5" />
                    <span>{{ isSaving ? 'Saving...' : 'Save & Apply' }}</span>
                  </button>
                </div>
              </div>

              <!-- ── STRUCTURED ACCORDION + NOTEBOOK SHEET VIEW ── -->
              <div v-if="viewMode === 'visual'" class="flex-1 overflow-y-auto p-4 space-y-2.5 select-text">
                <div v-if="jsonError" class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-700 flex items-center gap-2.5">
                  <AlertCircle class="w-4 h-4 shrink-0" />
                  <div>
                    <div class="font-bold">Invalid JSON Syntax</div>
                    <div class="font-mono text-[11px] mt-0.5">{{ jsonError }} — Switch to Raw JSON to fix.</div>
                  </div>
                </div>

                <div
                  v-else
                  v-for="card in topLevelCards"
                  :key="card.key"
                  class="bg-white rounded-xl border border-slate-200/90 shadow-sm overflow-hidden transition-all"
                  :class="expandedCards[card.key] ? 'border-slate-300' : 'hover:border-slate-300'"
                >
                  <!-- Accordion Header -->
                  <button
                    type="button"
                    @click="toggleCard(card.key)"
                    class="w-full px-4 py-3 flex items-center justify-between gap-4 text-left bg-white hover:bg-slate-50/70 transition-colors cursor-pointer"
                  >
                    <div class="flex items-center gap-3 min-w-0">
                      <div class="w-8 h-8 rounded-lg bg-[#0b1f3a]/5 border border-slate-200 flex items-center justify-center text-blue-600 shrink-0">
                        <component :is="getCardIcon(card.key)" class="w-4 h-4" />
                      </div>
                      <div class="min-w-0">
                        <div class="flex items-center gap-2 flex-wrap">
                          <span class="text-sm font-bold text-slate-800 tracking-tight">
                            {{ card.title }}
                          </span>
                          <span
                            v-if="card.versionBadge"
                            class="px-1.5 py-0.5 text-[10px] font-mono font-semibold rounded bg-blue-50 text-blue-700 border border-blue-200/80"
                          >
                            v{{ card.versionBadge }}
                          </span>
                          <span
                            v-for="pill in card.summaryPills"
                            :key="pill"
                            class="px-1.5 py-0.5 text-[10px] font-mono rounded bg-slate-100 text-slate-600 border border-slate-200/70"
                          >
                            {{ pill }}
                          </span>
                        </div>
                        <p v-if="card.subtitle" class="text-[11px] text-slate-500 truncate mt-0.5">
                          {{ card.subtitle }}
                        </p>
                      </div>
                    </div>

                    <!-- Far-Right Dropdown Arrow -->
                    <div
                      class="w-7 h-7 rounded-md flex items-center justify-center text-slate-500 transition-transform duration-200 shrink-0"
                      :class="expandedCards[card.key] ? 'rotate-180 text-blue-600 bg-blue-50' : 'hover:bg-slate-100'"
                    >
                      <ChevronDown class="w-4 h-4" />
                    </div>
                  </button>

                  <!-- Expanded Notebook-Style Key | Value Ledger (Flat, No Nested Tiles) -->
                  <div v-if="expandedCards[card.key]" class="border-t border-slate-200/80 bg-white">

                    <!-- Contextual Note for Python Packages -->
                    <div
                      v-if="selectedFile === 'python.json' && card.key === 'packages'"
                      class="px-4 py-2.5 bg-blue-50/70 border-b border-blue-200/70 flex items-start gap-2 text-[11px] text-blue-900 leading-relaxed"
                    >
                      <Info class="w-3.5 h-3.5 text-blue-600 shrink-0 mt-0.5" />
                      <span>
                        <strong>Additional Packages:</strong> To install or manage extra packages directly inside your active Python virtual environment (<code class="font-mono text-blue-800">deloc-env</code>), go to <strong>Plugins → Python → Installed Packages</strong>.
                      </span>
                    </div>

                    <!-- Contextual Note for Java JVM Options & Custom JARs -->
                    <div
                      v-if="selectedFile === 'java.json' && card.key === 'jvm_option_settings'"
                      class="px-4 py-2.5 bg-blue-50/70 border-b border-blue-200/70 flex items-start gap-2 text-[11px] text-blue-900 leading-relaxed"
                    >
                      <Info class="w-3.5 h-3.5 text-blue-600 shrink-0 mt-0.5" />
                      <span>
                        <strong>Extra JVM Options &amp; Custom JARs:</strong> Add custom JVM flags below (or via <strong>Raw JSON</strong>) and save to apply them to Spark/JVM sessions. To attach additional JDBC or connector JARs (PostgreSQL, MongoDB, Delta Lake), install or upload them from <strong>Plugins → Java (JDK) → JAR Dependencies</strong>.
                      </span>
                    </div>

                    <!-- 1. Direct Top-Level Properties (Left Topic | Right Value) -->
                    <div v-if="card.primitives.length > 0" class="divide-y divide-slate-100">
                      <div
                        v-for="field in card.primitives"
                        :key="field.key"
                        class="grid grid-cols-12 items-center px-4 py-2 hover:bg-slate-50/60 transition-colors text-xs"
                      >
                        <div class="col-span-4 pr-3 font-medium text-slate-500">
                          {{ formatLabel(field.key) }}
                        </div>
                        <div class="col-span-8 min-w-0">
                          <!-- Read-only description/name/notes -->
                          <span v-if="isReadOnlyField(field.key)" class="text-slate-600 leading-relaxed">
                            {{ field.value }}
                          </span>
                          <!-- Boolean Toggle -->
                          <div v-else-if="typeof field.value === 'boolean'" class="flex items-center gap-2.5">
                            <button
                              type="button"
                              @click="updateNestedValue([card.key, field.key], !field.value)"
                              :class="[
                                'w-8 h-4.5 rounded-full transition-colors relative cursor-pointer',
                                field.value ? 'bg-blue-600' : 'bg-slate-300'
                              ]"
                            >
                              <span
                                :class="[
                                  'block w-3.5 h-3.5 rounded-full bg-white shadow transition-transform absolute top-[2px]',
                                  field.value ? 'translate-x-[16px]' : 'translate-x-[2px]'
                                ]"
                              ></span>
                            </button>
                            <span class="font-mono text-[11px] text-slate-600">{{ field.value ? 'true' : 'false' }}</span>
                          </div>
                          <!-- Inline Editable Number -->
                          <input
                            v-else-if="typeof field.value === 'number'"
                            type="number"
                            :value="field.value"
                            @input="updateNestedValue([card.key, field.key], Number($event.target.value))"
                            class="w-full px-2 py-1 text-xs font-mono text-slate-800 bg-transparent border border-transparent hover:border-slate-200 focus:bg-slate-50 focus:border-blue-400 focus:outline-none rounded transition-colors"
                          />
                          <!-- Inline Editable String -->
                          <input
                            v-else
                            type="text"
                            :value="field.value"
                            @input="updateNestedValue([card.key, field.key], $event.target.value)"
                            class="w-full px-2 py-1 text-xs font-mono text-slate-800 bg-transparent border border-transparent hover:border-slate-200 focus:bg-slate-50 focus:border-blue-400 focus:outline-none rounded transition-colors"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- 2. Top-Level Primitive Arrays (Vertical list for long flags like jvm_options, chips for short values) -->
                    <div v-if="card.primitiveArrays.length > 0" class="divide-y divide-slate-100 border-t border-slate-100">
                      <template v-for="arrField in card.primitiveArrays" :key="arrField.key">
                        <!-- Vertical clean list for JVM options / long flags -->
                        <div v-if="arrField.key === 'jvm_options'" class="divide-y divide-slate-100">
                          <div
                            v-for="(item, idx) in arrField.value"
                            :key="idx"
                            class="px-4 py-1.5 font-mono text-[11.5px] text-slate-700 break-all flex items-center justify-between gap-2 hover:bg-slate-50/60 group"
                          >
                            <span>{{ item }}</span>
                            <button
                              type="button"
                              @click="removeArrayItem([card.key, arrField.key], idx)"
                              class="text-slate-300 hover:text-rose-600 opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer shrink-0"
                              title="Remove option"
                            >
                              <X class="w-3 h-3" />
                            </button>
                          </div>
                          <div class="px-4 py-2 bg-slate-50/40">
                            <input
                              v-model="arrayDrafts[`${card.key}.${arrField.key}`]"
                              @keyup.enter="addArrayItem([card.key, arrField.key], `${card.key}.${arrField.key}`)"
                              type="text"
                              placeholder="+ Add JVM option and press Enter..."
                              class="w-full px-2.5 py-1 text-[11px] font-mono bg-white border border-slate-200 rounded focus:outline-none focus:border-blue-400"
                            />
                          </div>
                        </div>

                        <!-- Compact chips for short arrays (e.g. supported_versions) -->
                        <div
                          v-else
                          class="grid grid-cols-12 items-start px-4 py-2.5 hover:bg-slate-50/60 transition-colors text-xs"
                        >
                          <div class="col-span-4 pr-3 font-medium text-slate-500 pt-0.5">
                            {{ formatLabel(arrField.key) }}
                          </div>
                          <div class="col-span-8 flex flex-wrap items-center gap-1.5">
                            <span
                              v-for="(item, idx) in arrField.value"
                              :key="idx"
                              class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-blue-50 text-blue-800 border border-blue-200/80 font-mono text-[11px]"
                            >
                              <span>{{ item }}</span>
                              <button
                                type="button"
                                @click="removeArrayItem([card.key, arrField.key], idx)"
                                class="text-blue-400 hover:text-rose-600 cursor-pointer"
                              >
                                <X class="w-2.5 h-2.5" />
                              </button>
                            </span>
                            <input
                              v-model="arrayDrafts[`${card.key}.${arrField.key}`]"
                              @keyup.enter="addArrayItem([card.key, arrField.key], `${card.key}.${arrField.key}`)"
                              type="text"
                              placeholder="+ Add"
                              class="w-20 px-2 py-0.5 text-[11px] font-mono bg-slate-50 border border-slate-200 rounded focus:bg-white focus:outline-none focus:border-blue-400"
                            />
                          </div>
                        </div>
                      </template>
                    </div>

                    <!-- 3. Object Arrays (e.g. compatibility_matrix) -->
                    <div v-for="objArr in card.objectArrays" :key="objArr.key" class="border-t border-slate-200/80">
                      <div class="px-4 py-1.5 bg-slate-50/90 border-b border-slate-100 text-[10.5px] font-bold uppercase tracking-wider text-slate-500">
                        {{ formatLabel(objArr.key) }}
                      </div>
                      <div class="divide-y divide-slate-200/70">
                        <div v-for="(row, rIdx) in objArr.value" :key="rIdx" class="divide-y divide-slate-100">
                          <div
                            v-for="(val, colKey) in row"
                            :key="colKey"
                            class="grid grid-cols-12 items-start px-4 py-1.5 hover:bg-slate-50/50 text-xs"
                          >
                            <div class="col-span-4 pr-3 font-medium text-slate-500">{{ formatLabel(colKey) }}</div>
                            <div class="col-span-8 font-mono text-slate-800">
                              <span v-if="Array.isArray(val)">{{ val.join(', ') }}</span>
                              <span v-else :class="isReadOnlyField(colKey) ? 'font-sans text-slate-600' : ''">{{ val }}</span>
                            </div>
                          </div>
                        </div>
                      </div>
                    </div>

                    <!-- 4. Nested Sub-Sections (Runtime, JDBC, Extensions, Packages, etc.) -->
                    <div v-for="sub in card.nestedObjects" :key="sub.key" class="border-t border-slate-200/80">
                      <div class="px-4 py-1.5 bg-slate-50/90 border-b border-slate-100 flex items-center justify-between">
                        <span class="text-[10.5px] font-bold uppercase tracking-wider text-slate-500">
                          {{ formatLabel(sub.key) }}
                        </span>
                      </div>

                      <!-- Flat Left Topic | Right Value Rows for Sub-Section Primitives -->
                      <div v-if="sub.primitives.length > 0" class="divide-y divide-slate-100">
                        <div
                          v-for="pf in sub.primitives"
                          :key="pf.key"
                          class="grid grid-cols-12 items-center px-4 py-2 hover:bg-slate-50/60 transition-colors text-xs"
                        >
                          <div class="col-span-4 pr-3 font-medium text-slate-500">
                            {{ formatLabel(pf.key) }}
                          </div>
                          <div class="col-span-8 min-w-0">
                            <span v-if="isReadOnlyField(pf.key)" class="text-slate-600">{{ pf.value }}</span>
                            <input
                              v-else-if="typeof pf.value === 'number'"
                              type="number"
                              :value="pf.value"
                              @input="updateNestedValue([card.key, sub.key, pf.key], Number($event.target.value))"
                              class="w-full px-2 py-1 text-xs font-mono text-slate-800 bg-transparent border border-transparent hover:border-slate-200 focus:bg-slate-50 focus:border-blue-400 focus:outline-none rounded transition-colors"
                            />
                            <input
                              v-else
                              type="text"
                              :value="pf.value"
                              @input="updateNestedValue([card.key, sub.key, pf.key], $event.target.value)"
                              class="w-full px-2 py-1 text-xs font-mono text-slate-800 bg-transparent border border-transparent hover:border-slate-200 focus:bg-slate-50 focus:border-blue-400 focus:outline-none rounded transition-colors"
                            />
                          </div>
                        </div>
                      </div>

                      <!-- Flat Rows for Sub-Section Children (Extensions, Packages, Interpreters, IPAM, etc.) -->
                      <div v-if="sub.children.length > 0" class="divide-y divide-slate-100">
                        <template v-for="child in sub.children" :key="child.key">
                          <!-- Catalog Item (e.g. python packages { version, description } or pgvector { description }) -->
                          <div
                            v-if="child.isCatalogItem"
                            class="grid grid-cols-12 items-center px-4 py-2 hover:bg-slate-50/60 transition-colors text-xs"
                          >
                            <div class="col-span-4 pr-3 font-mono font-semibold text-slate-700 flex items-center gap-1.5 min-w-0">
                              <span class="truncate">{{ child.key }}</span>
                              <span v-if="child.value.type" class="text-[9.5px] font-mono text-slate-500 bg-slate-100 px-1.5 py-0.2 rounded border border-slate-200 shrink-0">
                                {{ child.value.type }}
                              </span>
                            </div>
                            <div class="col-span-8 flex items-center justify-between gap-3 min-w-0">
                              <span class="text-slate-600 leading-snug">
                                {{ child.value.description || '' }}
                              </span>
                              <input
                                v-if="child.value.version !== undefined"
                                type="text"
                                :value="child.value.version"
                                @input="updateNestedValue([card.key, sub.key, child.key, 'version'], $event.target.value)"
                                class="w-24 shrink-0 px-2 py-0.5 text-[11px] font-mono text-blue-700 font-semibold bg-blue-50/60 border border-blue-200/80 hover:border-blue-400 focus:bg-white focus:border-blue-500 focus:outline-none rounded text-right transition-colors"
                                title="Click to edit package version"
                              />
                            </div>
                          </div>

                          <!-- Grouped Category (e.g. python packages category, java spark_3_5, network ipam config) -->
                          <div v-else>
                            <div class="px-4 py-1.5 bg-slate-50/50 text-[10.5px] font-semibold text-slate-500 border-b border-slate-100">
                              {{ formatLabel(child.key) }}
                            </div>

                            <!-- Array Value -->
                            <div v-if="Array.isArray(child.value)" class="divide-y divide-slate-100">
                              <template v-for="(arrEl, aIdx) in child.value" :key="aIdx">
                                <template v-if="typeof arrEl === 'object' && arrEl !== null">
                                  <div
                                    v-for="(v, k) in arrEl"
                                    :key="k"
                                    class="grid grid-cols-12 items-center px-4 py-1.5 text-xs hover:bg-slate-50/50"
                                  >
                                    <div class="col-span-4 pr-3 font-medium text-slate-500">{{ formatLabel(k) }}</div>
                                    <div class="col-span-8 font-mono text-slate-800">{{ v }}</div>
                                  </div>
                                </template>
                                <div v-else class="px-4 py-1.5 font-mono text-[11px] text-slate-700 break-all flex items-center justify-between gap-2 hover:bg-slate-50/60 group">
                                  <span>{{ arrEl }}</span>
                                  <button
                                    type="button"
                                    @click="removeArrayItem([card.key, sub.key, child.key], aIdx)"
                                    class="text-slate-300 hover:text-rose-600 opacity-0 group-hover:opacity-100 transition-opacity cursor-pointer shrink-0"
                                    title="Remove item"
                                  >
                                    <X class="w-3 h-3" />
                                  </button>
                                </div>
                              </template>
                              <div
                                v-if="child.value.length === 0 || typeof child.value[0] !== 'object'"
                                class="px-4 py-2 bg-slate-50/40 flex items-center gap-2"
                              >
                                <input
                                  v-model="arrayDrafts[`${card.key}.${sub.key}.${child.key}`]"
                                  @keyup.enter="addArrayItem([card.key, sub.key, child.key], `${card.key}.${sub.key}.${child.key}`)"
                                  type="text"
                                  placeholder="+ Add option and press Enter..."
                                  class="flex-1 px-2.5 py-1 text-[11px] font-mono bg-white border border-slate-200 rounded focus:outline-none focus:border-blue-400"
                                />
                              </div>
                            </div>

                            <!-- Nested Map (e.g. pandas: { version, description }) -->
                            <div v-else-if="typeof child.value === 'object' && child.value !== null" class="divide-y divide-slate-100">
                              <div
                                v-for="(grandVal, grandKey) in child.value"
                                :key="grandKey"
                                class="grid grid-cols-12 items-baseline px-4 py-2 hover:bg-slate-50/60 transition-colors text-xs"
                              >
                                <div class="col-span-4 pr-3 font-mono font-medium text-slate-700">
                                  {{ grandKey }}
                                </div>
                                <div class="col-span-8 min-w-0">
                                  <div v-if="grandVal && typeof grandVal === 'object' && !Array.isArray(grandVal)" class="flex items-center justify-between gap-3">
                                    <span class="text-slate-600 leading-snug">{{ grandVal.description || '' }}</span>
                                    <input
                                      v-if="grandVal.version !== undefined"
                                      type="text"
                                      :value="grandVal.version"
                                      @input="updateNestedValue([card.key, sub.key, child.key, grandKey, 'version'], $event.target.value)"
                                      class="w-24 shrink-0 px-2 py-0.5 text-[11px] font-mono text-blue-700 font-semibold bg-blue-50/60 border border-blue-200/80 hover:border-blue-400 focus:bg-white focus:border-blue-500 focus:outline-none rounded text-right transition-colors"
                                      title="Click to edit package version"
                                    />
                                  </div>
                                  <div v-else-if="Array.isArray(grandVal)" class="font-mono text-[11px] text-slate-700 break-all leading-relaxed">
                                    {{ grandVal.join(', ') }}
                                  </div>
                                  <span v-else class="font-mono text-slate-800">{{ grandVal }}</span>
                                </div>
                              </div>
                            </div>
                          </div>
                        </template>
                      </div>
                    </div>

                  </div>
                </div>
              </div>

              <!-- ── RAW JSON FALLBACK VIEW ── -->
              <div v-else class="flex-1 relative overflow-hidden flex flex-col p-3 bg-[#1e222b]">
                <textarea
                  v-model="editorContent"
                  @keydown.tab.prevent="handleTab"
                  spellcheck="false"
                  class="w-full h-full bg-[#15171e] text-slate-100 font-mono text-xs p-3.5 rounded-lg border border-slate-800 focus:outline-none focus:border-blue-500/50 focus:ring-1 focus:ring-blue-500/30 resize-none leading-relaxed selection:bg-blue-600/40"
                  placeholder="Loading configuration..."
                ></textarea>
              </div>

              <!-- Save Toast -->
              <div
                v-if="saveMessage"
                class="px-4 py-2 bg-emerald-50 border-t border-emerald-200 text-emerald-800 text-xs font-medium flex items-center justify-between flex-shrink-0"
              >
                <div class="flex items-center gap-2">
                  <Check class="w-3.5 h-3.5 text-emerald-600" />
                  <span>{{ saveMessage }}</span>
                </div>
                <button @click="saveMessage = ''" class="text-emerald-600 hover:text-emerald-900 cursor-pointer">
                  <X class="w-3.5 h-3.5" />
                </button>
              </div>

            </div>
          </div>

          <!-- Free Resize Handles (Edges & Corners) -->
          <template v-if="!isMaximized">
            <div @mousedown.prevent="startResize($event, 'e')" class="absolute top-2 bottom-3 right-0 w-1.5 cursor-ew-resize z-20" />
            <div @mousedown.prevent="startResize($event, 'w')" class="absolute top-2 bottom-3 left-0 w-1.5 cursor-ew-resize z-20" />
            <div @mousedown.prevent="startResize($event, 's')" class="absolute bottom-0 left-3 right-3 h-1.5 cursor-ns-resize z-20" />
            <div @mousedown.prevent="startResize($event, 'n')" class="absolute top-0 left-3 right-3 h-1.5 cursor-ns-resize z-20" />
            <div @mousedown.prevent="startResize($event, 'sw')" class="absolute bottom-0 left-0 w-3.5 h-3.5 cursor-nesw-resize z-30" />
            <div @mousedown.prevent="startResize($event, 'ne')" class="absolute top-0 right-0 w-3.5 h-3.5 cursor-nesw-resize z-30" />
            <div @mousedown.prevent="startResize($event, 'nw')" class="absolute top-0 left-0 w-3.5 h-3.5 cursor-nwse-resize z-30" />
            <!-- Bottom-Right Corner Grip (Visible Subtle Handle) -->
            <div
              @mousedown.prevent="startResize($event, 'se')"
              class="absolute bottom-0 right-0 w-4 h-4 cursor-nwse-resize z-30 flex items-end justify-end p-0.5 text-slate-400 hover:text-blue-600 transition-colors"
              title="Drag corner to resize"
            >
              <svg viewBox="0 0 12 12" class="w-3 h-3" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round">
                <line x1="11" y1="5" x2="5" y2="11" />
                <line x1="11" y1="8.5" x2="8.5" y2="11" />
              </svg>
            </div>
          </template>

        </div>
      </div>
    </Transition>

    <!-- ── Critical Configuration Change Warning Modal ── -->
    <Transition name="fade">
      <div
        v-if="warningModal.isOpen"
        class="fixed inset-0 z-[240] flex items-center justify-center bg-slate-900/60 backdrop-blur-[2px] p-4 select-none"
        @click.self="warningModal.isOpen = false"
      >
        <div class="bg-white rounded-xl shadow-2xl border border-amber-300/90 w-[460px] max-w-[95vw] overflow-hidden font-sans">
          <!-- Warning Header -->
          <div class="px-5 py-3.5 bg-amber-50/90 border-b border-amber-200/80 flex items-center justify-between">
            <div class="flex items-center gap-2.5">
              <div class="w-7 h-7 rounded-full bg-amber-100 text-amber-600 border border-amber-200 flex items-center justify-center shrink-0">
                <AlertTriangle class="w-4 h-4" />
              </div>
              <div>
                <h3 class="text-sm font-bold text-slate-800 tracking-tight">Important Configuration Change</h3>
                <p class="text-[10.5px] text-amber-800/80">config/{{ selectedFile }}</p>
              </div>
            </div>
            <button
              type="button"
              @click="warningModal.isOpen = false"
              class="text-slate-400 hover:text-slate-700 p-1 rounded hover:bg-amber-100/70 transition-colors cursor-pointer"
            >
              <X class="w-4 h-4" />
            </button>
          </div>

          <!-- Body -->
          <div class="p-5 space-y-3.5">
            <p class="text-xs text-slate-600 leading-relaxed">
              You are modifying critical system parameters. Incorrect values may prevent services, Docker containers, or host runtimes from starting properly.
            </p>

            <!-- List of changed critical fields -->
            <div class="rounded-lg border border-slate-200 bg-slate-50/80 divide-y divide-slate-200/70 max-h-40 overflow-y-auto">
              <div
                v-for="item in warningModal.changedFields"
                :key="item.path"
                class="px-3 py-2 text-[11px] flex flex-col gap-0.5"
              >
                <span class="font-mono font-semibold text-slate-700">{{ item.path }}</span>
                <div class="font-mono text-[10.5px] flex items-center gap-1.5 flex-wrap">
                  <span class="text-rose-600 line-through">{{ item.oldVal }}</span>
                  <span class="text-slate-400">→</span>
                  <span class="text-emerald-700 font-semibold">{{ item.newVal }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Footer -->
          <div class="px-5 py-3 bg-slate-50 border-t border-slate-200/80 flex items-center justify-end gap-2">
            <button
              type="button"
              @click="warningModal.isOpen = false"
              class="px-3.5 py-1.5 text-xs font-medium text-slate-600 hover:text-slate-800 hover:bg-slate-200/70 rounded-md transition-colors cursor-pointer"
            >
              Cancel
            </button>
            <button
              type="button"
              @click="confirmCriticalSave"
              :disabled="isSaving"
              class="px-4 py-1.5 text-xs font-semibold text-white bg-amber-600 hover:bg-amber-700 rounded-md transition-colors shadow-sm flex items-center gap-1.5 cursor-pointer disabled:opacity-60"
            >
              <Save class="w-3.5 h-3.5" />
              <span>{{ isSaving ? 'Saving...' : 'Confirm & Save' }}</span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, watch, computed, onMounted, onUnmounted } from 'vue'
import {
  SlidersHorizontal, X, Check, AlertCircle, AlertTriangle, Info, Save, Code2, RotateCcw,
  ChevronDown, LayoutList, Database, Network, Terminal, BookOpen, Cpu, Package, FileJson,
  Maximize2, Minimize2
} from 'lucide-vue-next'
import {
  GetConfigFile, SaveConfigFile, ListConfigFiles
} from '../../wailsjs/go/bindings/Service.js'
import { EventsOn } from '../../wailsjs/runtime/runtime.js'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close'])

const selectedFile = ref('services.json')
const editorContent = ref('')
const originalContent = ref('')
const viewMode = ref('visual')
const isSaving = ref(false)
const saveMessage = ref('')
const expandedCards = ref({})
const arrayDrafts = ref({})
const warningModal = ref({
  isOpen: false,
  changedFields: []
})

// ── Free Modal Resize & Maximize State ──
const modalWidth = ref(940)
const modalHeight = ref(640)
const isMaximized = ref(false)
let resizeState = null

const modalStyle = computed(() => {
  if (isMaximized.value) {
    return {
      width: 'calc(100vw - 24px)',
      height: 'calc(100vh - 24px)',
      maxWidth: 'calc(100vw - 24px)',
      maxHeight: 'calc(100vh - 24px)'
    }
  }
  return {
    width: `${modalWidth.value}px`,
    height: `${modalHeight.value}px`,
    maxWidth: 'calc(100vw - 24px)',
    maxHeight: 'calc(100vh - 24px)'
  }
})

function toggleMaximize() {
  isMaximized.value = !isMaximized.value
}

function startResize(e, dir) {
  resizeState = {
    dir,
    startX: e.clientX,
    startY: e.clientY,
    startW: modalWidth.value,
    startH: modalHeight.value
  }
  window.addEventListener('mousemove', onResizeMove)
  window.addEventListener('mouseup', stopResize)
}

function onResizeMove(e) {
  if (!resizeState) return
  const dx = e.clientX - resizeState.startX
  const dy = e.clientY - resizeState.startY
  const maxW = window.innerWidth - 24
  const maxH = window.innerHeight - 24
  const minW = 620
  const minH = 420

  // Multiply by 2 because modal is flexbox-centered, keeping dragged edge locked 1:1 to cursor
  if (resizeState.dir.includes('e')) {
    modalWidth.value = Math.min(maxW, Math.max(minW, Math.round(resizeState.startW + dx * 2)))
  } else if (resizeState.dir.includes('w')) {
    modalWidth.value = Math.min(maxW, Math.max(minW, Math.round(resizeState.startW - dx * 2)))
  }

  if (resizeState.dir.includes('s')) {
    modalHeight.value = Math.min(maxH, Math.max(minH, Math.round(resizeState.startH + dy * 2)))
  } else if (resizeState.dir.includes('n')) {
    modalHeight.value = Math.min(maxH, Math.max(minH, Math.round(resizeState.startH - dy * 2)))
  }
}

function stopResize() {
  resizeState = null
  window.removeEventListener('mousemove', onResizeMove)
  window.removeEventListener('mouseup', stopResize)
}

onUnmounted(() => {
  stopResize()
})

// Critical config keys that require an explicit warning confirmation before saving
const CRITICAL_KEYS = new Set([
  'image',
  'type',
  'version',
  'default_port',
  'default_data_dir',
  'default_database',
  'default_user',
  'container_name',
  'driver',
  'subnet',
  'gateway',
  'name',
  'venv_path',
  'venv_name',
  'package_manager',
  'recommended_version',
  'supported_versions',
  'default_install_dir',
  'driver_class',
  'maven_coordinate',
  'launch_command',
  'download_url_template',
  'runtime',
  'jvm_options'
])

const configFiles = ref([
  { name: 'services.json', description: 'Database services & container specifications' },
  { name: 'network.json', description: 'Docker bridge network, subnets, and aliases' },
  { name: 'python.json', description: 'Python virtualenv and package compatibility' },
  { name: 'java.json', description: 'Java OpenJDK runtime and JVM options' },
  { name: 'scala.json', description: 'Scala compiler versions and SBT build tool matrix' },
  { name: 'notebook.json', description: 'JupyterLab and Apache Zeppelin extensions' }
])

const parsedJson = computed(() => {
  if (!editorContent.value.trim()) return null
  try {
    return JSON.parse(editorContent.value)
  } catch {
    return null
  }
})

const jsonError = computed(() => {
  if (!editorContent.value.trim()) return 'Empty configuration'
  try {
    JSON.parse(editorContent.value)
    return null
  } catch (err) {
    return err.message.replace(/^JSON.parse: /, '')
  }
})

// True only when current content genuinely differs from disk content
const hasUnsavedChanges = computed(() => {
  if (!originalContent.value && !editorContent.value) return false
  try {
    const cur = JSON.stringify(JSON.parse(editorContent.value))
    const orig = JSON.stringify(JSON.parse(originalContent.value))
    return cur !== orig
  } catch {
    return editorContent.value !== originalContent.value
  }
})

function isReadOnlyField(key) {
  const k = String(key).toLowerCase()
  return k === 'description' || k === 'notes' || k === 'name'
}

const topLevelCards = computed(() => {
  const data = parsedJson.value
  if (!data || typeof data !== 'object' || Array.isArray(data)) return []

  return Object.entries(data).map(([key, val]) => {
    const isObj = val && typeof val === 'object' && !Array.isArray(val)
    const primitives = []
    const primitiveArrays = []
    const objectArrays = []
    const nestedObjects = []

    if (isObj) {
      for (const [k, v] of Object.entries(val)) {
        if (v === null || typeof v !== 'object') {
          // Skip redundant name/description inside body if already shown in card header
          if (k === 'name' || k === 'description') continue
          primitives.push({ key: k, value: v })
        } else if (Array.isArray(v)) {
          if (v.length > 0 && typeof v[0] === 'object' && v[0] !== null) {
            objectArrays.push({ key: k, value: v })
          } else {
            primitiveArrays.push({ key: k, value: v })
          }
        } else {
          const subPrimitives = []
          const subChildren = []
          for (const [sk, sv] of Object.entries(v)) {
            if (sv === null || typeof sv !== 'object') {
              subPrimitives.push({ key: sk, value: sv })
            } else {
              const isCatalogItem = !Array.isArray(sv) && (
                'description' in sv || 'version' in sv
              ) && Object.values(sv).every(x => typeof x !== 'object' || x === null)
              subChildren.push({ key: sk, value: sv, isCatalogItem })
            }
          }
          nestedObjects.push({
            key: k,
            value: v,
            primitives: subPrimitives,
            children: subChildren
          })
        }
      }
    } else if (Array.isArray(val)) {
      if (val.length > 0 && typeof val[0] === 'object' && val[0] !== null) {
        objectArrays.push({ key, value: val })
      } else {
        primitiveArrays.push({ key, value: val })
      }
    }

    const title = (isObj && typeof val.name === 'string' && val.name)
      ? val.name
      : formatLabel(key)
    const versionBadge = isObj ? (val.version || val.recommended_version || '') : ''
    const subtitle = isObj && typeof val.description === 'string'
      ? val.description
      : buildFallbackSubtitle(key, val)

    const summaryPills = []
    if (isObj) {
      if (val.runtime?.image) summaryPills.push(val.runtime.image)
      if (val.runtime?.default_port) summaryPills.push(`:${val.runtime.default_port}`)
      if (val.default_port) summaryPills.push(`:${val.default_port}`)
      if (val.driver) summaryPills.push(val.driver)
      if (val.package_manager) summaryPills.push(val.package_manager)
      if (val.distribution) summaryPills.push(val.distribution)
    }

    return {
      key,
      title,
      versionBadge,
      subtitle,
      summaryPills,
      primitives,
      primitiveArrays,
      objectArrays,
      nestedObjects
    }
  })
})

const allExpanded = computed(() => {
  if (topLevelCards.value.length === 0) return false
  return topLevelCards.value.every(c => expandedCards.value[c.key])
})

function buildFallbackSubtitle(key, val) {
  if (Array.isArray(val)) return `${val.length} configured entries`
  if (!val || typeof val !== 'object') return ''
  const count = Object.keys(val).length
  if (val.venv_path) return `Virtualenv: ${val.venv_path}`
  if (val.default_install_dir) return `Install Dir: ${val.default_install_dir}`
  if (val.runtime && typeof val.runtime === 'string') return `Runtime: ${val.runtime}`
  return `${count} configuration ${count === 1 ? 'property' : 'properties'}`
}

function formatLabel(key) {
  const special = {
    jvm_option_settings: 'JVM Option Settings',
    jvm_options: 'JVM Options',
    jdbc: 'JDBC',
    ipam: 'IPAM',
    service_dns_aliases: 'Service DNS Aliases'
  }
  const low = String(key).toLowerCase()
  if (special[low]) return special[low]
  return String(key)
    .replace(/[_-]+/g, ' ')
    .replace(/\b\w/g, c => c.toUpperCase())
}

function formatFileTitle(filename) {
  const base = filename.replace(/\.json$/i, '')
  const map = {
    services: 'Services',
    network: 'Network',
    python: 'Python',
    java: 'Java (JDK)',
    scala: 'Scala & SBT',
    notebook: 'Notebooks'
  }
  return map[base.toLowerCase()] || formatLabel(base)
}

function getFileIcon(filename) {
  const f = filename.toLowerCase()
  if (f.includes('service')) return Database
  if (f.includes('network')) return Network
  if (f.includes('notebook')) return BookOpen
  if (f.includes('java') || f.includes('scala') || f.includes('python')) return Terminal
  return FileJson
}

function getCardIcon(key) {
  const k = key.toLowerCase()
  if (k.includes('postgres') || k.includes('mongo') || k.includes('db') || k.includes('sql')) return Database
  if (k.includes('network')) return Network
  if (k.includes('package')) return Package
  if (k.includes('jupyter') || k.includes('zeppelin')) return BookOpen
  if (k.includes('compat') || k.includes('build') || k.includes('jvm')) return Cpu
  return SlidersHorizontal
}

function toggleCard(key) {
  expandedCards.value[key] = !expandedCards.value[key]
}

function toggleAllCards() {
  const target = !allExpanded.value
  const next = {}
  for (const c of topLevelCards.value) {
    next[c.key] = target
  }
  expandedCards.value = next
}

function updateNestedValue(path, newVal) {
  const data = parsedJson.value
  if (!data) return
  const clone = JSON.parse(JSON.stringify(data))
  let cur = clone
  for (let i = 0; i < path.length - 1; i++) {
    if (cur[path[i]] === undefined || cur[path[i]] === null) return
    cur = cur[path[i]]
  }
  cur[path[path.length - 1]] = newVal
  editorContent.value = JSON.stringify(clone, null, 2)
}

function addArrayItem(path, draftKey) {
  const raw = (arrayDrafts.value[draftKey] || '').trim()
  if (!raw) return
  const data = parsedJson.value
  if (!data) return
  const clone = JSON.parse(JSON.stringify(data))
  let cur = clone
  for (let i = 0; i < path.length - 1; i++) {
    cur = cur[path[i]]
  }
  const arr = cur[path[path.length - 1]]
  if (Array.isArray(arr) && !arr.includes(raw)) {
    arr.push(raw)
    editorContent.value = JSON.stringify(clone, null, 2)
  }
  arrayDrafts.value[draftKey] = ''
}

function removeArrayItem(path, idx) {
  const data = parsedJson.value
  if (!data) return
  const clone = JSON.parse(JSON.stringify(data))
  let cur = clone
  for (let i = 0; i < path.length - 1; i++) {
    cur = cur[path[i]]
  }
  const arr = cur[path[path.length - 1]]
  if (Array.isArray(arr)) {
    arr.splice(idx, 1)
    editorContent.value = JSON.stringify(clone, null, 2)
  }
}

watch(() => props.isOpen, async (opened) => {
  if (opened) {
    await fetchFilesList()
    await loadFile(selectedFile.value)
  }
})

onMounted(() => {
  if (typeof EventsOn === 'function') {
    EventsOn('settings:updated', async () => {
      if (props.isOpen) {
        await loadFile(selectedFile.value)
      }
    })
  }
})

async function fetchFilesList() {
  try {
    if (typeof ListConfigFiles === 'function') {
      const list = await ListConfigFiles()
      if (list && list.length) {
        configFiles.value = list
      }
    }
  } catch (err) {
    console.warn('Could not list config files:', err)
  }
}

async function selectFile(filename) {
  selectedFile.value = filename
  saveMessage.value = ''
  expandedCards.value = {}
  await loadFile(filename)
}

async function loadFile(filename) {
  try {
    if (typeof GetConfigFile === 'function') {
      const content = await GetConfigFile(filename)
      editorContent.value = content || '{}'
      originalContent.value = content || '{}'
    } else {
      editorContent.value = '{}'
      originalContent.value = '{}'
    }
    expandedCards.value = {}
  } catch (err) {
    console.error('Failed to load config file:', err)
    editorContent.value = `// Failed to load ${filename}: ${err?.message || err}`
    originalContent.value = editorContent.value
  }
}

async function reloadCurrentFile() {
  saveMessage.value = ''
  await loadFile(selectedFile.value)
}

function formatJson() {
  try {
    const parsed = JSON.parse(editorContent.value)
    editorContent.value = JSON.stringify(parsed, null, 2)
  } catch {
    // ignore
  }
}

function handleTab(e) {
  const start = e.target.selectionStart
  const end = e.target.selectionEnd
  editorContent.value = editorContent.value.substring(0, start) + '  ' + editorContent.value.substring(end)
  setTimeout(() => {
    e.target.selectionStart = e.target.selectionEnd = start + 2
  }, 0)
}

// Recursively diff original vs updated JSON to find modified critical keys
function findCriticalChanges(origObj, curObj, prefix = '', results = []) {
  if (origObj === curObj) return results
  if (
    origObj === null || curObj === null ||
    typeof origObj !== 'object' || typeof curObj !== 'object' ||
    Array.isArray(origObj) !== Array.isArray(curObj)
  ) {
    const leafKey = prefix.split('.').pop() || ''
    if (CRITICAL_KEYS.has(leafKey.toLowerCase()) || selectedFile.value === 'network.json') {
      results.push({
        path: prefix || selectedFile.value,
        oldVal: Array.isArray(origObj) ? origObj.join(', ') : String(origObj ?? '(empty)'),
        newVal: Array.isArray(curObj) ? curObj.join(', ') : String(curObj ?? '(empty)')
      })
    }
    return results
  }

  if (Array.isArray(origObj) && Array.isArray(curObj)) {
    if (JSON.stringify(origObj) !== JSON.stringify(curObj)) {
      const leafKey = prefix.split('.').pop() || ''
      if (CRITICAL_KEYS.has(leafKey.toLowerCase()) || selectedFile.value === 'network.json') {
        results.push({
          path: prefix,
          oldVal: origObj.map(v => typeof v === 'object' ? JSON.stringify(v) : String(v)).join(', '),
          newVal: curObj.map(v => typeof v === 'object' ? JSON.stringify(v) : String(v)).join(', ')
        })
      }
    }
    return results
  }

  const allKeys = new Set([...Object.keys(origObj), ...Object.keys(curObj)])
  for (const k of allKeys) {
    const nextPath = prefix ? `${prefix}.${k}` : k
    findCriticalChanges(origObj[k], curObj[k], nextPath, results)
  }
  return results
}

function handleSaveClick() {
  if (jsonError.value || !hasUnsavedChanges.value) return
  try {
    const orig = JSON.parse(originalContent.value)
    const cur = JSON.parse(editorContent.value)
    const critical = findCriticalChanges(orig, cur)
    if (critical.length > 0) {
      warningModal.value = {
        isOpen: true,
        changedFields: critical
      }
      return
    }
  } catch {
    // fallback to direct save
  }
  saveCurrentFile()
}

async function confirmCriticalSave() {
  warningModal.value.isOpen = false
  await saveCurrentFile()
}

async function saveCurrentFile() {
  if (jsonError.value) return
  isSaving.value = true
  saveMessage.value = ''
  try {
    if (typeof SaveConfigFile === 'function') {
      await SaveConfigFile(selectedFile.value, editorContent.value)
      originalContent.value = editorContent.value
      saveMessage.value = `Saved and applied to config/${selectedFile.value}`
      setTimeout(() => {
        if (saveMessage.value) saveMessage.value = ''
      }, 4000)
    }
  } catch (err) {
    alert(`Failed to save configuration: ${err?.message || err}`)
  } finally {
    isSaving.value = false
  }
}

function close() {
  emit('close')
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
