<script lang="ts">
  interface Props {
    checked: boolean
    onCheckedChange: (checked: boolean) => void
    name?: string
    /** Accessible name when the switch is not wrapped in a <label>. */
    label?: string
    disabled?: boolean
  }

  const { checked, onCheckedChange, name, label, disabled = false }: Props = $props()
</script>

<span class="tgl-switch">
  <input
    type="checkbox"
    role="switch"
    aria-label={label}
    class="tgl-input"
    {name}
    {checked}
    {disabled}
    onchange={(event) => onCheckedChange((event.target as HTMLInputElement).checked)}
  />
  <span class="tgl-track" aria-hidden="true">
    <span class="tgl-thumb"></span>
  </span>
</span>

<style>
  .tgl-switch {
    position: relative;
    display: inline-flex;
    align-items: center;
    width: 2.25rem;
    height: 1.25rem;
    flex-shrink: 0;
  }

  .tgl-input {
    position: absolute;
    inset: -0.25rem -0.125rem;
    width: calc(100% + 0.25rem);
    height: calc(100% + 0.5rem);
    margin: 0;
    opacity: 0;
    cursor: pointer;
    z-index: 1;
  }

  .tgl-track {
    display: block;
    width: 100%;
    height: 100%;
    background: var(--vcv-color-revoked);
    border-radius: var(--vcv-radius-full);
    transition: background-color 0.15s;
  }

  .tgl-thumb {
    display: block;
    width: 1rem;
    height: 1rem;
    margin: 0.125rem;
    background: var(--vcv-color-on-accent);
    border-radius: 50%;
    box-shadow: var(--vcv-shadow-button);
    transition: transform 0.15s ease-out;
  }

  .tgl-input:checked + .tgl-track {
    background: var(--vcv-color-primary-strong);
  }

  .tgl-input:checked + .tgl-track .tgl-thumb {
    transform: translateX(1rem);
  }

  .tgl-input:focus-visible + .tgl-track {
    outline: 2px solid var(--vcv-color-focus-outline);
    outline-offset: 2px;
  }

  .tgl-input:disabled {
    cursor: not-allowed;
  }

  .tgl-input:disabled + .tgl-track {
    opacity: 0.6;
  }
</style>
