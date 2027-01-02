// @vitest-environment jsdom
import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/svelte'
import type { Certificate, ExpirationThresholds } from '$lib/types'

const { copyToClipboard } = vi.hoisted(() => ({ copyToClipboard: vi.fn() }))

vi.mock('$lib/utils/clipboard', () => ({ copyToClipboard }))

vi.mock('$lib/stores/i18n.svelte', () => ({
  getI18n: () => ({
    t: (_key: string, fallback?: string, params?: Record<string, string | number>) =>
      Object.entries(params ?? {}).reduce(
        (acc, [name, value]) => acc.replaceAll(`{${name}}`, String(value)),
        fallback ?? _key,
      ),
  }),
}))

import CertTable from '$lib/components/CertTable.svelte'

const thresholds: ExpirationThresholds = { critical: 7, warning: 30 }

const cert: Certificate = {
  id: 'vault1|pki-int:aa:bb',
  serialNumber: 'aa:bb',
  commonName: 'web.example.com',
  sans: ['api.example.com'],
  certType: 'machine',
  createdAt: '2024-01-01T00:00:00Z',
  expiresAt: '2999-01-01T00:00:00Z',
  revoked: false,
}

const statusMeta = {
  valid: { label: 'Valid', desc: 'All good' },
  warning: { label: 'Warning', desc: '≤ 30 days' },
  critical: { label: 'Critical', desc: '≤ 7 days' },
  expired: { label: 'Expired', desc: 'Past expiry' },
  revoked: { label: 'Revoked', desc: 'Revoked by CA' },
}

const baseProps = {
  certs: [cert],
  loading: false,
  initialLoad: false,
  hasInventory: true,
  hasActiveFilters: false,
  showVaultMount: false,
  noVaultsConfigured: false,
  noMountsConfigured: false,
  refreshing: false,
  compact: false,
  statusMeta,
  thresholds,
  sortKey: 'expiresAt' as const,
  sortDir: 'asc' as const,
  onSort: vi.fn(),
  onSelect: vi.fn(),
  onClearFilters: vi.fn(),
}

describe('CertTable', () => {
  it('renders a clickable row with certificate name and details label', () => {
    render(CertTable, { props: baseProps })

    expect(screen.getByRole('button', { name: 'web.example.com: Details' })).toBeInTheDocument()
    expect(screen.getByText('web.example.com')).toBeInTheDocument()
    expect(screen.getByText('api.example.com')).toBeInTheDocument()
  })

  it('marks the active sort column with aria-sort and the direction icon', () => {
    render(CertTable, { props: baseProps })

    const commonNameHead = screen.getByRole('columnheader', { name: /common name/i })
    const expiresHead = screen.getByRole('columnheader', { name: /expires/i })
    expect(commonNameHead).toHaveAttribute('aria-sort', 'none')
    expect(expiresHead).toHaveAttribute('aria-sort', 'ascending')
    expect(expiresHead.querySelector('.vcv-th-sort-icon')).toHaveAttribute('data-direction', 'asc')
    expect(expiresHead.querySelector('.vcv-th-sort-icon svg')).not.toBeNull()
  })

  it('reports the sort key when a column header is clicked', async () => {
    const onSort = vi.fn()
    render(CertTable, { props: { ...baseProps, onSort } })

    await fireEvent.click(screen.getByRole('button', { name: 'Common Name' }))
    expect(onSort).toHaveBeenCalledWith('commonName')

    await fireEvent.click(screen.getByRole('button', { name: 'Expires' }))
    expect(onSort).toHaveBeenCalledWith('expiresAt')
  })

  it('reflects descending direction on the active column', () => {
    render(CertTable, { props: { ...baseProps, sortKey: 'commonName', sortDir: 'desc' } })

    const commonNameHead = screen.getByRole('columnheader', { name: /common name/i })
    expect(commonNameHead).toHaveAttribute('aria-sort', 'descending')
    expect(commonNameHead.querySelector('.vcv-th-sort-icon')).toHaveAttribute('data-direction', 'desc')
    expect(commonNameHead.querySelector('.vcv-th-sort-icon svg')).not.toBeNull()
  })

  it('virtualizes large lists: renders a window, not every row', () => {
    const many = Array.from({ length: 150 }, (_, i) => ({
      ...cert,
      id: `vault1|pki:cert-${i}`,
      serialNumber: `cert-${i}`,
      commonName: `host-${i}.example.com`,
    }))
    const { container } = render(CertTable, { props: { ...baseProps, certs: many } })

    // First rows are present; the tail stays out of the DOM.
    expect(screen.getByText('host-0.example.com')).toBeInTheDocument()
    expect(screen.queryByText('host-149.example.com')).not.toBeInTheDocument()
    const rows = container.querySelectorAll('tbody tr.vcv-row-clickable')
    expect(rows.length).toBeGreaterThan(0)
    expect(rows.length).toBeLessThan(many.length)
    // The table still advertises the full row count to assistive tech.
    expect(screen.getByRole('table')).toHaveAttribute('aria-rowcount', String(many.length + 1))
  })
  it('shows the certificate type in the meta row', () => {
    render(CertTable, { props: baseProps })

    expect(screen.getByText('Machine')).toBeInTheDocument()
  })

  it('marks the table as compact when the density toggle is on', () => {
    const { container } = render(CertTable, { props: { ...baseProps, compact: true } })

    expect(container.querySelector('.vcv-table')?.classList.contains('vcv-table-compact')).toBe(true)
  })

  it('copies the common name without opening the detail dialog', async () => {
    const onSelect = vi.fn()
    copyToClipboard.mockResolvedValue(true)
    render(CertTable, { props: { ...baseProps, onSelect } })

    await fireEvent.click(screen.getByRole('button', { name: 'Copy common name: web.example.com' }))

    expect(copyToClipboard).toHaveBeenCalledWith('web.example.com')
    expect(onSelect).not.toHaveBeenCalled()
  })

  it('moves focus between rows with the arrow keys', async () => {
    const second = { ...cert, id: 'vault1|pki-int:cc:dd', serialNumber: 'cc:dd', commonName: 'api.example.com' }
    render(CertTable, { props: { ...baseProps, certs: [cert, second] } })

    const buttons = screen.getAllByRole('button', { name: /: Details/ })
    buttons[0].focus()
    await fireEvent.keyDown(buttons[0], { key: 'ArrowDown' })

    expect(document.activeElement).toBe(buttons[1])
  })

  it('does not put role=button on the row itself', () => {
    const { container } = render(CertTable, { props: baseProps })

    expect(container.querySelector('tbody tr')?.getAttribute('role')).toBeNull()
  })

  it('shows the first-run admin call to action when nothing is configured', () => {
    render(CertTable, { props: { ...baseProps, certs: [], noVaultsConfigured: true } })

    expect(screen.getByRole('link', { name: 'Open admin panel' })).toHaveAttribute('href', '/admin')
  })

  it('marks the table busy while a refetch is in flight', () => {
    const { container } = render(CertTable, { props: { ...baseProps, refreshing: true } })

    const wrapper = container.querySelector('.vcv-table-wrapper')
    expect(wrapper?.classList.contains('vcv-table-stale')).toBe(true)
    expect(wrapper).toHaveAttribute('aria-busy', 'true')
  })

  it('only gives the table its own scroll container when virtualized', () => {
    const { container, unmount } = render(CertTable, { props: baseProps })
    expect(container.querySelector('.vcv-table-wrapper')?.classList.contains('vcv-table-scroll')).toBe(false)
    unmount()

    const many = Array.from({ length: 150 }, (_, i) => ({
      ...cert,
      id: `vault1|pki:cert-${i}`,
      serialNumber: `cert-${i}`,
      commonName: `host-${i}.example.com`,
    }))
    const big = render(CertTable, { props: { ...baseProps, certs: many } })
    expect(big.container.querySelector('.vcv-table-wrapper')?.classList.contains('vcv-table-scroll')).toBe(true)
  })

  it('shows a retryable error instead of the empty state when the load failed', async () => {
    const onRetry = vi.fn()
    render(CertTable, { props: { ...baseProps, certs: [], loadError: 'HTTP 500', onRetry } })

    expect(screen.getByRole('alert')).toHaveTextContent("Couldn't load certificates.")
    expect(screen.getByText('HTTP 500')).toBeInTheDocument()
    await fireEvent.click(screen.getByRole('button', { name: 'Retry' }))
    expect(onRetry).toHaveBeenCalledOnce()
  })
})
