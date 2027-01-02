<script lang="ts">
  import Search from '@lucide/svelte/icons/search'
  import CertTypeSelect from '$lib/components/CertTypeSelect.svelte'
  import { getI18n } from '$lib/stores/i18n.svelte'
  import type { CertTypeFilter } from '$lib/utils/cert-filter'

  interface Props {
    search: string
    certTypeFilter: CertTypeFilter
    mountFilter: string[] | null
    allMountsCount: number
    onSearchInput: (value: string) => void
    onCertTypeChange: (value: CertTypeFilter) => void
    onOpenMountModal: () => void
    issuer: string
    keyAlgorithm: string
    keySize: number | null
    issuers: string[]
    algorithms: string[]
    keySizes: number[]
    onIssuerChange: (value: string) => void
    onAlgorithmChange: (value: string) => void
    onKeySizeChange: (value: number | null) => void
  }

  const { search, certTypeFilter, mountFilter, allMountsCount, onSearchInput, onCertTypeChange, onOpenMountModal, issuer, keyAlgorithm, keySize, issuers, algorithms, keySizes, onIssuerChange, onAlgorithmChange, onKeySizeChange }: Props =
    $props()
  const i18n = getI18n()
</script>

<div id="vcv-filter-bar" class="vcv-filter-bar">
  <div class="vcv-filter-bar-inner">
    <div class="vcv-filter-palette">
      <div class="vcv-palette-item vcv-palette-item-wide">
        <button type="button" class="vcv-mount-filter" onclick={onOpenMountModal}>
          {#if mountFilter === null || mountFilter.length === allMountsCount}
            {i18n.t('sourcesButtonAll', 'All mounts ({total})', { total: allMountsCount })}
          {:else}
            {i18n.t('sourcesButtonPartial', '{selected} / {total} mounts', {
              selected: mountFilter.length,
              total: allMountsCount,
            })}
          {/if}
        </button>
      </div>
      <label class="vcv-palette-item vcv-palette-item-wide">
        <span class="vcv-palette-label">{i18n.t('filterIssuer', 'Issuer')}</span>
        <select
          class="vcv-select h-9 vcv-filter-issuer-select"
          aria-label={i18n.t('filterIssuer', 'Issuer')}
          value={issuer}
          onchange={(e) => onIssuerChange(e.currentTarget.value)}
        >
          <option value="">{i18n.t('filterAll', 'All')}</option>
          {#each issuers as option (option)}
            <option value={option} title={option}>{option}</option>
          {/each}
        </select>
      </label>
      <label class="vcv-palette-item">
        <span class="vcv-palette-label">{i18n.t('filterKeyAlgorithm', 'Key algorithm')}</span>
        <select
          class="vcv-select h-9"
          aria-label={i18n.t('filterKeyAlgorithm', 'Key algorithm')}
          value={keyAlgorithm}
          onchange={(e) => onAlgorithmChange(e.currentTarget.value)}
        >
          <option value="">{i18n.t('filterAll', 'All')}</option>
          {#each algorithms as option (option)}
            <option value={option}>{option}</option>
          {/each}
        </select>
      </label>
      <label class="vcv-palette-item">
        <span class="vcv-palette-label">{i18n.t('filterKeySize', 'Key size')}</span>
        <select
          class="vcv-select h-9"
          aria-label={i18n.t('filterKeySize', 'Key size')}
          value={keySize ?? ''}
          onchange={(e) => onKeySizeChange(e.currentTarget.value ? Number(e.currentTarget.value) : null)}
        >
          <option value="">{i18n.t('filterAll', 'All')}</option>
          {#each keySizes as option (option)}
            <option value={option}>{i18n.t('filterKeySizeBits', '{size} bits', { size: option })}</option>
          {/each}
        </select>
      </label>
      <span class="vcv-palette-separator" aria-hidden="true"></span>
      <div class="vcv-palette-item vcv-palette-item-wide">
        <span class="vcv-palette-label">{i18n.t('filterChipCertType', 'Type')}</span>
        <CertTypeSelect value={certTypeFilter} onChange={onCertTypeChange} />
      </div>
    </div>
    <div class="vcv-search-wrapper">
      <Search class="vcv-search-icon h-[18px] w-[18px]" aria-hidden="true" />
      <input
        id="vcv-search"
        class="vcv-input vcv-input-search"
        type="search"
        aria-label={i18n.t('searchLabel', 'Search certificates')}
        placeholder={i18n.t('searchPlaceholder', 'Search certificates, serials, SANs…')}
        value={search}
        oninput={(event) => onSearchInput((event.target as HTMLInputElement).value)}
      />
      {#if !search}
        <kbd class="vcv-search-shortcut" title={i18n.t('shortcutsLine', '/ focuses search · Ctrl/⌘ K opens commands')} aria-label={i18n.t('searchShortcutHint', 'Press / to focus search')}>/</kbd>
      {/if}
    </div>
  </div>
</div>
