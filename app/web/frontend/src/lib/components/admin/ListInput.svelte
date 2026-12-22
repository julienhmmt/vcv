<script lang="ts">
  import { untrack } from 'svelte'
  import type { ComponentProps } from 'svelte'
  import { Input } from '$lib/components/ui/input'

  interface Props extends Omit<ComponentProps<typeof Input>, 'value' | 'type' | 'files' | 'oninput'> {
    values: string[]
    onChange: (values: string[]) => void
  }

  const { values, onChange, ...rest }: Props = $props()

  function parse(text: string): string[] {
    return text
      .split(',')
      .map((part) => part.trim())
      .filter(Boolean)
  }

  // Keep what was typed as is: rebuilding the text from the parsed list on every
  // keystroke would eat trailing commas and move the caret.
  let raw = $state(untrack(() => values.join(', ')))

  // Only an outside change (discard, save) replaces the text.
  $effect(() => {
    const incoming = values
    untrack(() => {
      if (parse(raw).join('\n') !== incoming.join('\n')) raw = incoming.join(', ')
    })
  })

  function oninput(event: Event): void {
    raw = (event.target as HTMLInputElement).value
    onChange(parse(raw))
  }
</script>

<Input {...rest} type="text" autocapitalize="off" spellcheck={false} value={raw} {oninput} />
