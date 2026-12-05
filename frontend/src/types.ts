export type ViewMode = 'source' | 'split' | 'preview'

export const APP_VERSION = 'v1.0.1'

export interface OpenDocument {
  id: string
  path: string
  name: string
  content: string
  revision: string
}

export interface RecentFile {
  id: string
  path: string
  name: string
  pinned?: boolean
}

export interface RecentFileList {
  revision: number
  files: RecentFile[] | null
}

export interface DocumentTab extends OpenDocument {
  key: string
  locked: boolean
  savedContent: string
  generation: number
}

export interface Settings {
  proxyEnabled: boolean
  proxyAddress: string
}

export interface UpdateInfo {
  currentVersion: string
  latestVersion: string
  hasUpdate: boolean
  notes: string
  publishedAt: string
  assetName: string
  assetURL: string
  assetSize: number
}
