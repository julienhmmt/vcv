// @vitest-environment jsdom
import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/svelte'

vi.mock('$lib/stores/i18n.svelte', () => ({
  LANGUAGES: [
    { code: 'en', name: 'English' },
    { code: 'fr', name: 'Français' },
  ],
  getI18n: () => ({ t: (_key: string, fallback?: string) => fallback ?? _key }),
}))

import HeaderSettings from '$lib/components/HeaderSettings.svelte'

function props(overrides = {}) {
  return {
    autoRefreshSec: 0,
    autoRefreshOptions: [0, 30],
    autoRefreshLabel: (s: number) => (s === 0 ? 'Off' : `${s}s`),
    onAutoRefreshChange: vi.fn(),
    dark: false,
    onToggleTheme: vi.fn(),
    lang: 'en',
    onLangChange: vi.fn(),
    ...overrides,
  }
}

describe('HeaderSettings', () => {
  it('keeps refresh, language and theme behind one button and forwards changes', async () => {
    const p = props()
    render(HeaderSettings, { props: p })
    expect(screen.queryByLabelText('Auto-refresh')).toBeNull()

    await fireEvent.click(screen.getByRole('button', { name: 'Display and refresh settings' }))
    await fireEvent.change(await screen.findByLabelText('Auto-refresh'), { target: { value: '30' } })
    expect(p.onAutoRefreshChange).toHaveBeenCalledWith(30)

    await fireEvent.change(screen.getByLabelText('Language'), { target: { value: 'fr' } })
    expect(p.onLangChange).toHaveBeenCalledWith('fr')

    await fireEvent.click(screen.getByRole('button', { name: /dark mode/i }))
    expect(p.onToggleTheme).toHaveBeenCalled()
  })
})
