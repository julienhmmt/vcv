// @vitest-environment jsdom
import { afterEach, describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent, within } from '@testing-library/svelte'
import type { SettingsFile, VaultInstance } from '$lib/types'

vi.mock('$lib/stores/i18n.svelte', () => ({
  getI18n: () => ({
    t: (_key: string, fallback?: string, params?: Record<string, string>) =>
      (fallback ?? _key).replace(/\{(\w+)\}/g, (match, name: string) => params?.[name] ?? match),
  }),
}))

import { api } from '$lib/api'
import AdminPanel from '$lib/components/admin/AdminPanel.svelte'

function settings(overrides: Partial<SettingsFile> = {}): SettingsFile {
  return {
    app: { env: 'dev', port: 52000 },
    certificates: { expiration_thresholds: { critical: 7, warning: 30 } },
    metrics: {},
    cors: {},
    notifications: { webhook_url: '' },
    vaults: [],
    ...overrides,
  }
}

function baseProps(settingsOverrides: Partial<SettingsFile> = {}) {
  return {
    settings: settings(settingsOverrides),
    statuses: [],
    loading: false,
    error: null,
    successMessage: null,
    onSave: vi.fn(),
    onAddVault: vi.fn(async () => null),
    onInvalidateCache: vi.fn(),
    onLogout: vi.fn(),
  }
}

describe('AdminPanel restart banner', () => {
  it('shows the restart warning only when a restart is required', () => {
    const { unmount } = render(AdminPanel, { props: baseProps() })
    expect(screen.queryByText('Restart vcv to apply these changes')).toBeNull()
    unmount()

    render(AdminPanel, { props: { ...baseProps(), restartRequired: true } })
    expect(screen.getByText('Restart vcv to apply these changes')).toBeTruthy()
  })
})

describe('AdminPanel webhook URL field', () => {
  it('starts empty when the server has no webhook configured', () => {
    render(AdminPanel, { props: baseProps() })

    const input = screen.getByPlaceholderText('New webhook URL') as HTMLInputElement
    expect(input.value).toBe('')
  })

  it('submits the entered webhook URL on save', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps(), onSave } })

    const input = screen.getByPlaceholderText('New webhook URL')
    await fireEvent.input(input, { target: { value: 'https://hooks.example.com/new' } })

    const form = input.closest('form')
    expect(form).not.toBeNull()
    await fireEvent.submit(form as HTMLFormElement)

    expect(onSave).toHaveBeenCalledTimes(1)
    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.notifications?.webhook_url).toBe('https://hooks.example.com/new')
  })
})

describe('AdminPanel stored webhook URL', () => {
  const stored = { notifications: { webhook_url: '', webhook_url_set: true } }

  it('offers no removal when nothing is stored', () => {
    render(AdminPanel, { props: baseProps() })
    expect(screen.queryByText('A URL is stored.')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Remove' })).toBeNull()
  })

  it('removes the stored URL on save', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps(stored), onSave } })

    await fireEvent.click(screen.getByRole('button', { name: 'Remove' }))
    expect(screen.getByText('The stored URL will be removed when you save.')).toBeInTheDocument()

    await fireEvent.submit(screen.getByPlaceholderText('New webhook URL').closest('form') as HTMLFormElement)
    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.notifications).toEqual({ webhook_url: '', webhook_url_set: false })
  })

  it('keeps the stored URL after an undo', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps(stored), onSave } })

    await fireEvent.click(screen.getByRole('button', { name: 'Remove' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(screen.getByText('A URL is stored.')).toBeInTheDocument()

    await fireEvent.submit(screen.getByPlaceholderText('New webhook URL').closest('form') as HTMLFormElement)
    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.notifications?.webhook_url_set).toBe(true)
  })
})

describe('AdminPanel routed webhooks', () => {
  function notificationsSection(container: HTMLElement): HTMLElement {
    const section = container.querySelector('#notifications')
    if (!(section instanceof HTMLElement)) throw new Error('notifications section missing')
    return section
  }

  it('renders one row per configured target with its levels checked', () => {
    const { container } = render(
      AdminPanel,
      {
        props: baseProps({
          notifications: {
            webhook_url: '',
            webhooks: [
              { url: '', levels: ['critical'] },
              { url: '', levels: [] },
            ],
          },
        }),
      },
    )

    const section = within(notificationsSection(container))
    expect(section.getByText('Routed webhooks')).toBeInTheDocument()
    const checkboxes = section.getAllByRole('checkbox') as HTMLInputElement[]
    expect(checkboxes).toHaveLength(4)
    // First row: warning off, critical on. Second row (all tiers): both on.
    expect(checkboxes.map((c) => c.checked)).toEqual([false, true, true, true])
  })

  it('adds a row defaulting to all tiers and removes rows', async () => {
    const { container } = render(AdminPanel, { props: baseProps() })
    const section = () => within(notificationsSection(container))

    await fireEvent.click(section().getByRole('button', { name: 'Add webhook' }))
    const checkboxes = section().getAllByRole('checkbox') as HTMLInputElement[]
    expect(checkboxes).toHaveLength(2)
    expect(checkboxes.every((c) => c.checked)).toBe(true)

    await fireEvent.click(section().getByRole('button', { name: 'Add webhook' }))
    expect(section().getAllByRole('checkbox')).toHaveLength(4)

    await fireEvent.click(section().getAllByRole('button', { name: 'Remove' })[0])
    expect(section().getAllByRole('checkbox')).toHaveLength(2)
  })

  it('submits levels as a subset and omits them when all tiers apply', async () => {
    const onSave = vi.fn()
    const { container } = render(AdminPanel, { props: { ...baseProps(), onSave } })
    const section = within(notificationsSection(container))

    await fireEvent.click(section.getByRole('button', { name: 'Add webhook' }))
    await fireEvent.input(section.getByPlaceholderText('https://hooks.example.com/...'), { target: { value: 'https://hooks.example.com/a' } })
    const checkboxes = section.getAllByRole('checkbox') as HTMLInputElement[]
    // Uncheck warning on the new row: critical-only.
    await fireEvent.click(checkboxes[0])

    const form = section.getByPlaceholderText('New webhook URL').closest('form')
    await fireEvent.submit(form as HTMLFormElement)

    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.notifications?.webhooks).toEqual([{ url: 'https://hooks.example.com/a', levels: ['critical'] }])
  })
})

describe('AdminPanel masked round-trip', () => {
  it('resets the input to empty when new (masked) settings arrive after save', async () => {
    const { rerender } = render(AdminPanel, { props: baseProps() })

    const input = screen.getByPlaceholderText('New webhook URL') as HTMLInputElement
    await fireEvent.input(input, { target: { value: 'https://hooks.example.com/typed' } })
    expect(input.value).toBe('https://hooks.example.com/typed')

    // Server always returns a masked (empty) webhook_url, same as vault tokens.
    await rerender({ ...baseProps(), settings: settings({ notifications: { webhook_url: '' } }) })

    expect((screen.getByPlaceholderText('New webhook URL') as HTMLInputElement).value).toBe('')
  })
})

function vault(id: string, displayName: string): VaultInstance {
  return { id, original_id: id, display_name: displayName, address: `https://${id}.example`, pki_mounts: ['pki'], pki_mount: 'pki', enabled: true }
}

/** Stored vaults render collapsed; their fields exist only once opened. */
async function openVault(name: string): Promise<void> {
  await fireEvent.click(screen.getByRole('button', { name: new RegExp(`^${name}`) }))
}

describe('AdminPanel unsaved edits survive vault add and remove', () => {
  it('adding a vault keeps an unsaved threshold edit and lists the new vault', async () => {
    const onAddVault = vi.fn(async () => ({ ...vault('staging', 'Staging'), original_id: undefined, token: 't' }))
    render(AdminPanel, { props: { ...baseProps(), onAddVault } })

    await fireEvent.input(screen.getByDisplayValue('30'), { target: { value: '14' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Add vault' }))

    expect(onAddVault).toHaveBeenCalledTimes(1)
    expect(await screen.findByText('Staging')).toBeInTheDocument()
    expect(screen.getByDisplayValue('14')).toBeInTheDocument()
  })

  it('Remove drops the vault at once, Undo restores it in place', async () => {
    render(AdminPanel, { props: baseProps({ vaults: [vault('prod', 'Prod'), vault('edge', 'Edge')] }) })

    await openVault('Prod')
    await fireEvent.click(screen.getByRole('button', { name: 'Remove vault: Prod' }))
    expect(screen.queryByText('Prod')).not.toBeInTheDocument()
    expect(screen.getByText('Removed Prod.')).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    expect(screen.getByText('Prod')).toBeInTheDocument()
    expect(screen.queryByText('Removed Prod.')).not.toBeInTheDocument()
  })

  it('Save sends the reduced list after a removal', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps({ vaults: [vault('prod', 'Prod'), vault('edge', 'Edge')] }), onSave } })

    await openVault('Prod')
    await fireEvent.click(screen.getByRole('button', { name: 'Remove vault: Prod' }))
    expect(screen.getByText('Edge')).toBeInTheDocument()

    const form = screen.getByPlaceholderText('New webhook URL').closest('form')
    await fireEvent.submit(form as HTMLFormElement)
    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.vaults.map((v) => v.id)).toEqual(['edge'])
  })
})

describe('AdminPanel save bar', () => {
  it('disables Save and Discard until something changes, then shows the unsaved state', async () => {
    render(AdminPanel, { props: baseProps() })
    const save = screen.getByRole('button', { name: 'Save settings' }) as HTMLButtonElement
    const discard = screen.getByRole('button', { name: 'Discard' }) as HTMLButtonElement
    expect(save.disabled).toBe(true)
    expect(discard.disabled).toBe(true)
    expect(screen.queryByText('Unsaved changes')).toBeNull()

    await fireEvent.input(screen.getByDisplayValue('30'), { target: { value: '20' } })
    expect(save.disabled).toBe(false)
    expect(screen.getByText('Unsaved changes')).toBeInTheDocument()

    await fireEvent.click(discard)
    expect((screen.getByDisplayValue('30') as HTMLInputElement).value).toBe('30')
    expect(save.disabled).toBe(true)
  })

  it('blocks saving when critical is not lower than warning', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps(), onSave } })

    await fireEvent.input(screen.getByDisplayValue('7'), { target: { value: '45' } })
    expect(screen.getAllByText('Critical must be lower than warning.').length).toBeGreaterThan(0)
    expect((screen.getByRole('button', { name: 'Save settings' }) as HTMLButtonElement).disabled).toBe(true)

    const form = screen.getByPlaceholderText('New webhook URL').closest('form')
    await fireEvent.submit(form as HTMLFormElement)
    expect(onSave).not.toHaveBeenCalled()
  })

  it('saves on Ctrl+S only when there are edits', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps(), onSave } })

    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    expect(onSave).not.toHaveBeenCalled()

    await fireEvent.input(screen.getByDisplayValue('30'), { target: { value: '20' } })
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    expect(onSave).toHaveBeenCalledTimes(1)
  })

  it('shows save feedback inside the action bar', () => {
    render(AdminPanel, { props: { ...baseProps(), successMessage: 'Settings saved', error: 'Boom' } })
    expect(screen.getByText('Settings saved')).toBeInTheDocument()
    expect(screen.getByText('Boom')).toBeInTheDocument()
  })
})

describe('AdminPanel validation', () => {
  it('flags a malformed webhook URL inline and blocks Save', async () => {
    render(AdminPanel, { props: baseProps() })
    await fireEvent.input(screen.getByPlaceholderText('New webhook URL'), { target: { value: 'not a url' } })
    expect(screen.getAllByText('Enter a full http(s) URL.').length).toBeGreaterThan(0)
    expect(screen.getByText('Fix 1 highlighted fields to save.')).toBeInTheDocument()
    expect((screen.getByRole('button', { name: 'Save settings' }) as HTMLButtonElement).disabled).toBe(true)
  })

  it('requires a token for a newly added vault', async () => {
    const onAddVault = vi.fn(async () => ({ id: 'new', address: 'https://new.example', enabled: true }))
    render(AdminPanel, { props: { ...baseProps(), onAddVault } })
    await fireEvent.click(screen.getByRole('button', { name: 'Add vault' }))
    expect(await screen.findByText('A token is required for a new vault.')).toBeInTheDocument()
  })

  it('ignores a second Add vault click while the first is pending', async () => {
    let resolve: (v: VaultInstance) => void = () => {}
    const onAddVault = vi.fn(() => new Promise<VaultInstance>((r) => (resolve = r)))
    render(AdminPanel, { props: { ...baseProps(), onAddVault } })
    const add = screen.getByRole('button', { name: 'Add vault' })
    await fireEvent.click(add)
    await fireEvent.click(add)
    expect(onAddVault).toHaveBeenCalledTimes(1)
    resolve(vault('late', 'Late'))
  })

  it('clears stale feedback when the admin edits again', async () => {
    const onEdit = vi.fn()
    render(AdminPanel, { props: { ...baseProps(), onEdit } })
    expect(onEdit).not.toHaveBeenCalled()
    await fireEvent.input(screen.getByDisplayValue('30'), { target: { value: '20' } })
    expect(onEdit).toHaveBeenCalled()
  })
})

describe('AdminPanel vault rows', () => {
  it('keeps the ID field mounted and focused while its value changes', async () => {
    render(AdminPanel, { props: baseProps({ vaults: [vault('prod', 'Prod')] }) })
    await openVault('Prod')
    const id = screen.getByLabelText('ID') as HTMLInputElement
    id.focus()
    await fireEvent.input(id, { target: { value: 'prod2' } })
    expect(screen.getByLabelText('ID')).toBe(id)
    expect(document.activeElement).toBe(id)
  })

  it('reports a duplicate ID instead of crashing', async () => {
    render(AdminPanel, { props: baseProps({ vaults: [vault('prod', 'Prod'), vault('edge', 'Edge')] }) })
    await openVault('Prod')
    await fireEvent.input(screen.getByLabelText('ID'), { target: { value: 'edge' } })
    expect(screen.getByText('Another vault already uses this ID.')).toBeInTheDocument()
    expect(screen.getByText('Edge')).toBeInTheDocument()
  })

  it('keeps a trailing comma while typing PKI mounts', async () => {
    const onSave = vi.fn()
    render(AdminPanel, { props: { ...baseProps({ vaults: [vault('prod', 'Prod')] }), onSave } })
    await openVault('Prod')
    const mounts = screen.getByLabelText('PKI mounts') as HTMLInputElement
    await fireEvent.input(mounts, { target: { value: 'pki, p' } })
    await fireEvent.input(mounts, { target: { value: 'pki, ' } })
    expect(mounts.value).toBe('pki, ')
    await fireEvent.input(mounts, { target: { value: 'pki, edge' } })
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true })
    expect((onSave.mock.calls[0][0] as SettingsFile).vaults[0].pki_mounts).toEqual(['pki', 'edge'])
  })

  it('asks for the token after an address change, until the new address is saved', async () => {
    const warning = 'Enter the token again when you change the address or TLS settings.'
    const props = baseProps({ vaults: [vault('prod', 'Prod')] })
    const { rerender } = render(AdminPanel, { props })
    await openVault('Prod')
    expect(screen.queryByText(warning)).toBeNull()
    await fireEvent.input(screen.getByLabelText('Address'), { target: { value: 'https://moved.example' } })
    expect(screen.getByText(warning)).toBeInTheDocument()

    await rerender({ ...props, settings: settings({ vaults: [{ ...vault('prod', 'Prod'), address: 'https://moved.example' }] }) })
    expect(screen.getByLabelText('Address')).toHaveValue('https://moved.example')
    expect(screen.queryByText(warning)).toBeNull()
  })

  it('names the threshold fields', () => {
    render(AdminPanel, { props: baseProps() })
    expect(screen.getByLabelText('Critical (days)')).toHaveValue(7)
    expect(screen.getByLabelText('Warning (days)')).toHaveValue(30)
  })
})

describe('AdminPanel webhook service and test', () => {
  afterEach(() => vi.restoreAllMocks())

  it('saves the chosen service for the main and routed webhooks', async () => {
    const onSave = vi.fn()
    render(AdminPanel, {
      props: { ...baseProps({ notifications: { webhook_url: '', webhooks: [{ url: '', original_index: 0 }] } }), onSave },
    })
    await fireEvent.change(screen.getByRole('combobox', { name: 'Webhook URL: Service' }), { target: { value: 'teams' } })
    await fireEvent.change(screen.getByRole('combobox', { name: 'Routed webhook 1: Service' }), { target: { value: 'matrix' } })
    await fireEvent.submit(screen.getByPlaceholderText('New webhook URL').closest('form') as HTMLFormElement)

    const saved = onSave.mock.calls[0][0] as SettingsFile
    expect(saved.notifications?.webhook_format).toBe('teams')
    expect(saved.notifications?.webhooks).toEqual([{ url: '', format: 'matrix', original_index: 0 }])
  })

  it('tests the typed URL and hides the result after an edit', async () => {
    const test = vi.spyOn(api, 'adminTestWebhook').mockResolvedValue({ delivered: false, status: 404 })
    render(AdminPanel, { props: baseProps() })
    const button = screen.getByRole('button', { name: 'Send a test' }) as HTMLButtonElement
    expect(button.disabled).toBe(true)

    const input = screen.getByPlaceholderText('New webhook URL')
    await fireEvent.input(input, { target: { value: 'https://hooks.example.com/a' } })
    await fireEvent.click(button)
    expect(test).toHaveBeenCalledWith({ url: 'https://hooks.example.com/a', format: '' })
    expect(await screen.findByText('The service refused the message (status 404).')).toBeInTheDocument()

    await fireEvent.input(input, { target: { value: 'https://hooks.example.com/b' } })
    expect(screen.queryByText('The service refused the message (status 404).')).toBeNull()
  })

  it.each([
    [{ delivered: true }, 'Test message sent.'],
    [{ delivered: false }, 'No answer from this URL.'],
  ])('tests a stored routed URL: %o', async (response, message) => {
    const test = vi.spyOn(api, 'adminTestWebhook').mockResolvedValue(response)
    render(AdminPanel, { props: baseProps({ notifications: { webhook_url: '', webhooks: [{ url: '', original_index: 0 }] } }) })
    await fireEvent.click(screen.getAllByRole('button', { name: 'Send a test' })[1])
    expect(test).toHaveBeenCalledWith({ url: '', format: '', original_index: 0 })
    expect(await screen.findByText(message)).toBeInTheDocument()
  })

  it('says when the test itself fails', async () => {
    vi.spyOn(api, 'adminTestWebhook').mockRejectedValue(new Error('offline'))
    render(AdminPanel, { props: baseProps({ notifications: { webhook_url: '', webhook_url_set: true } }) })
    await fireEvent.click(screen.getByRole('button', { name: 'Send a test' }))
    expect(await screen.findByText('The test could not be run.')).toBeInTheDocument()
  })
})
