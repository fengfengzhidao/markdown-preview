<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { AppService } from '../../bindings/markdownlite'
import { APP_VERSION } from '../types'
import type { UpdateInfo } from '../types'

defineProps<{ dark: boolean }>()
const emit = defineEmits<{ close: []; toggleTheme: [] }>()
const dialog = ref<HTMLDialogElement>()
const section = ref<'update' | 'proxy' | 'appearance' | 'general'>('update')

const proxyEnabled = ref(false)
const proxyAddress = ref('')
const savingProxy = ref(false)
const proxyMessage = ref('')
const proxyError = ref(false)

const checking = ref(false)
const update = ref<UpdateInfo>()
const updateError = ref('')
const installing = ref(false)
const installMessage = ref('')

const testing = ref(false)
const testMessage = ref('')
const testError = ref(false)

const shortcutExists = ref(false)
const shortcutBusy = ref(false)
const shortcutMessage = ref('')

const presets = [
  { label: 'Clash Verge (7897)', address: 'http://127.0.0.1:7897' },
  { label: 'Clash (7890)', address: 'http://127.0.0.1:7890' },
  { label: 'v2rayN (10809)', address: 'http://127.0.0.1:10809' },
  { label: 'SOCKS5 (7897)', address: 'socks5://127.0.0.1:7897' },
]

function message(error: unknown) {
  return error instanceof Error ? error.message : String(error)
}

onMounted(async () => {
  dialog.value?.showModal()
  try {
    const settings = await AppService.GetSettings()
    proxyEnabled.value = settings.proxyEnabled
    proxyAddress.value = settings.proxyAddress
  } catch { /* Keep defaults when settings are unavailable. */ }
  try { shortcutExists.value = await AppService.HasStartMenuShortcut() } catch { /* Ignore when unsupported. */ }
})

function close() {
  dialog.value?.close()
  emit('close')
}

async function saveProxy() {
  savingProxy.value = true
  proxyMessage.value = ''
  try {
    await AppService.SaveProxySettings(proxyEnabled.value, proxyAddress.value)
    proxyMessage.value = '已保存'
    proxyError.value = false
  } catch (error) {
    proxyMessage.value = message(error)
    proxyError.value = true
  } finally {
    savingProxy.value = false
  }
}

function applyPreset(address: string) {
  proxyAddress.value = address
  proxyEnabled.value = true
}

async function testConnection() {
  testing.value = true
  testMessage.value = ''
  try { await AppService.SaveProxySettings(proxyEnabled.value, proxyAddress.value) } catch { /* Test with the last saved proxy. */ }
  try {
    testMessage.value = await AppService.TestGitHubConnection()
    testError.value = false
  } catch (error) {
    testMessage.value = message(error)
    testError.value = true
  } finally {
    testing.value = false
  }
}

async function checkUpdate() {
  checking.value = true
  updateError.value = ''
  update.value = undefined
  try {
    update.value = await AppService.CheckUpdate()
  } catch (error) {
    updateError.value = message(error)
  } finally {
    checking.value = false
  }
}

async function installUpdate() {
  installing.value = true
  installMessage.value = '正在下载并安装，应用将自动重启…'
  try {
    await AppService.DownloadAndInstallUpdate()
  } catch (error) {
    installMessage.value = message(error)
    installing.value = false
  }
}

async function refreshShortcut() {
  try { shortcutExists.value = await AppService.HasStartMenuShortcut() } catch { /* Ignore when unsupported. */ }
}

async function createShortcut() {
  shortcutBusy.value = true
  shortcutMessage.value = ''
  try {
    await AppService.CreateStartMenuShortcut()
    shortcutMessage.value = '已创建，开始菜单搜索“墨页”即可启动'
  } catch (error) {
    shortcutMessage.value = message(error)
  } finally {
    shortcutBusy.value = false
    await refreshShortcut()
  }
}

async function removeShortcut() {
  shortcutBusy.value = true
  shortcutMessage.value = ''
  try {
    await AppService.RemoveStartMenuShortcut()
    shortcutMessage.value = '已移除，启动时不再自动创建'
  } catch (error) {
    shortcutMessage.value = message(error)
  } finally {
    shortcutBusy.value = false
    await refreshShortcut()
  }
}
</script>

<template>
  <dialog ref="dialog" class="confirm-dialog settings-dialog" aria-labelledby="settings-title" @cancel.prevent="close">
    <header class="settings-header">
      <h2 id="settings-title">设置</h2>
      <button aria-label="关闭设置" title="关闭" @click="close">×</button>
    </header>

    <div class="settings-layout">
      <nav class="settings-nav" aria-label="设置分类">
        <button :class="{ active: section === 'update' }" @click="section = 'update'">软件更新</button>
        <button :class="{ active: section === 'proxy' }" @click="section = 'proxy'">网络代理</button>
        <button :class="{ active: section === 'appearance' }" @click="section = 'appearance'">外观</button>
        <button :class="{ active: section === 'general' }" @click="section = 'general'">通用</button>
      </nav>
      <div class="settings-content">
      <section v-if="section === 'update'" class="settings-card" aria-labelledby="settings-update-title">
        <h3 id="settings-update-title">软件更新</h3>
        <div class="update-row">
          <div class="update-status">
            <strong>当前版本 {{ APP_VERSION }}</strong>
            <span v-if="installing" class="update-hint">{{ installMessage }}</span>
            <span v-else-if="updateError" class="update-hint error">{{ updateError }}</span>
            <span v-else-if="update && update.hasUpdate" class="update-hint accent">发现新版本 v{{ update.latestVersion }}</span>
            <span v-else-if="update" class="update-hint">已是最新版本（v{{ update.latestVersion }}）</span>
            <span v-else class="update-hint">从 GitHub Releases 检查新版本</span>
          </div>
          <button class="settings-button" :disabled="checking || installing" @click="checkUpdate">{{ checking ? '检查中…' : '检查更新' }}</button>
        </div>
        <template v-if="update && update.hasUpdate && !installing">
          <p v-if="update.publishedAt" class="update-date">发布于 {{ update.publishedAt.slice(0, 10) }}</p>
          <pre v-if="update.notes" class="update-notes">{{ update.notes }}</pre>
          <div class="update-actions">
            <button class="settings-button primary" :disabled="installing || !update.assetURL" @click="installUpdate">立即更新</button>
            <span v-if="!update.assetURL" class="update-hint error">该版本没有适用于当前平台的安装包</span>
          </div>
        </template>
      </section>

      <section v-if="section === 'proxy'" class="settings-card" aria-labelledby="settings-proxy-title">
        <h3 id="settings-proxy-title">网络代理</h3>
        <p class="settings-description">配置 HTTP / HTTPS / SOCKS5 代理，用于加速从 GitHub 检查更新与下载安装包。</p>
        <div class="proxy-toggle">
          <span>启用网络代理</span>
          <button class="switch-track" :class="{ on: proxyEnabled }" role="switch" :aria-checked="proxyEnabled" :aria-label="proxyEnabled ? '关闭网络代理' : '启用网络代理'" @click="proxyEnabled = !proxyEnabled"><span /></button>
        </div>
        <label class="proxy-label" for="proxy-address">代理服务器地址</label>
        <div class="proxy-input-row">
          <input id="proxy-address" v-model="proxyAddress" type="text" placeholder="http://127.0.0.1:7890" autocomplete="off" spellcheck="false" :disabled="!proxyEnabled" />
          <button class="settings-button primary" :disabled="savingProxy" @click="saveProxy">{{ savingProxy ? '保存中' : '保存' }}</button>
        </div>
        <p v-if="proxyMessage" class="proxy-message" :class="{ error: proxyError }">{{ proxyMessage }}</p>
        <div class="proxy-presets">
          <span class="proxy-presets-label">常用本地代理：</span>
          <button v-for="preset in presets" :key="preset.address" class="proxy-preset" @click="applyPreset(preset.address)">{{ preset.label }}</button>
        </div>
        <div class="proxy-test">
          <button class="settings-button" :disabled="testing" @click="testConnection">{{ testing ? '测试中…' : '测试 GitHub 连接' }}</button>
          <span v-if="testMessage" class="proxy-message" :class="{ error: testError }">{{ testMessage }}</span>
        </div>
      </section>

      <section v-if="section === 'appearance'" class="settings-card" aria-labelledby="settings-appearance-title">
        <h3 id="settings-appearance-title">外观</h3>
        <p class="settings-description">切换浅色 / 黑夜主题，选择会在下次启动时恢复。</p>
        <div class="proxy-toggle">
          <span>黑夜模式</span>
          <button class="switch-track" :class="{ on: dark }" role="switch" :aria-checked="dark" :aria-label="dark ? '切换为浅色模式' : '切换为黑夜模式'" @click="$emit('toggleTheme')"><span /></button>
        </div>
      </section>

      <section v-if="section === 'general'" class="settings-card" aria-labelledby="settings-general-title">
        <h3 id="settings-general-title">通用</h3>
        <p class="settings-description">开始菜单快捷方式让 Windows 搜索能找到“墨页”。默认启动时自动保持快捷方式存在。</p>
        <div class="update-row">
          <div class="update-status">
            <strong>开始菜单快捷方式</strong>
            <span class="update-hint">{{ shortcutExists ? '已创建' : '未创建' }}</span>
          </div>
          <div class="shortcut-actions">
            <button class="settings-button" :disabled="shortcutBusy" @click="createShortcut">{{ shortcutExists ? '更新' : '创建' }}</button>
            <button class="settings-button" :disabled="shortcutBusy || !shortcutExists" @click="removeShortcut">移除</button>
          </div>
        </div>
        <p v-if="shortcutMessage" class="proxy-message">{{ shortcutMessage }}</p>
      </section>
      </div>
    </div>
  </dialog>
</template>