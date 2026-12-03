import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, expect, it, vi } from 'vitest'
import VersionBadge from '../VersionBadge.vue'

const mocks = vi.hoisted(() => ({ admin: true, upstream: vi.fn(), update: vi.fn(), version: vi.fn() }))

vi.mock('@/stores', () => ({
  useAuthStore: () => ({ isAdmin: mocks.admin }),
  useAppStore: () => ({ currentVersion: '1.1.19', buildType: 'release', hasUpdate: false, fetchVersion: mocks.version })
}))
vi.mock('@/api/admin/system', () => ({
  checkUpstreamRelease: mocks.upstream,
  performUpdate: mocks.update,
  restartService: vi.fn(),
  getRollbackVersions: vi.fn(),
  rollback: vi.fn()
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, params?: { version?: string }) => params?.version ? `${key} ${params.version}` : key })
}))

beforeEach(() => {
  vi.resetAllMocks()
  mocks.admin = true
  mocks.upstream.mockResolvedValue({ synced_version: 'v0.2.25', latest_version: 'v0.2.26', has_update: true, unavailable: false, release_url: 'https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.26' })
})

it('shows an upstream-only alert and refreshes both sources without enabling the installer', async () => {
  const badge = mount(VersionBadge, { global: { plugins: [createPinia()], stubs: { Icon: true } } })
  try {
    await flushPromises()
    const upstreamDot = badge.get('[title="version.upstreamUpdate"] span[aria-hidden="true"]')
    expect(upstreamDot.classes()).toContain('rounded-full')
    expect(badge.get('.sr-only').text()).toBe('version.upstreamBadge')
    await badge.get('button[aria-expanded]').trigger('click')
    expect(badge.text()).toContain('version.upstreamSynced v0.2.25')
    expect(badge.text()).toContain('version.upstreamLatest v0.2.26')
    expect(badge.get('a').attributes('href')).toBe('https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.26')
    expect(badge.text()).not.toContain('version.updateNow')
    await badge.get('button[aria-label="version.refresh"]').trigger('click')
    await flushPromises()
    expect(mocks.upstream).toHaveBeenLastCalledWith(true)
    expect(mocks.version).toHaveBeenLastCalledWith(true)
    expect(mocks.update).not.toHaveBeenCalled()
  } finally {
    badge.unmount()
  }
})

it('does not query releases for non-admins', () => {
  mocks.admin = false
  const badge = mount(VersionBadge, { props: { version: '1.1.19' }, global: { plugins: [createPinia()] } })
  try {
    expect(badge.text()).toBe('v1.1.19')
    expect(mocks.upstream).not.toHaveBeenCalled()
  } finally {
    badge.unmount()
  }
})
