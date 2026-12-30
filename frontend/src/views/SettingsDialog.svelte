<script lang="ts">
    import { untrack } from 'svelte';

    import {
        Alert,
        Badge,
        Button,
        Dialog,
        FormField,
        Icon,
        Select,
        Switch,
        toast,
        type SelectOption,
        type ThemeMode,
    } from 'tool-roll';

    import { errorText, StewardService } from '../lib/api';
    import { formatRelativeTime, formatVersion } from '../lib/format';
    import type { AppInfo, PackageSnapshot, StewardConfig } from '../lib/models';
    import { ensureMinimumBusy } from '../lib/timing';

    interface Props {
        open: boolean;
        appInfo: AppInfo;
        snapshot: PackageSnapshot;
        config: StewardConfig;
        theme: ThemeMode;
        dirty?: boolean;
        onSnapshot: (snapshot: PackageSnapshot) => void;
        onConfigSaved: (config: StewardConfig) => void;
        onInfoRefresh: () => Promise<void> | void;
        onClose: () => void;
    }

    let {
        open,
        appInfo,
        snapshot,
        config,
        theme,
        dirty = $bindable(false),
        onSnapshot,
        onConfigSaved,
        onInfoRefresh,
        onClose,
    }: Props = $props();

    let draft = $state<StewardConfig>(untrack(() => ({ ...config })));
    let baseline = $state(untrack(() => JSON.stringify(config)));
    let saving = $state(false);
    let error = $state('');
    let refreshing = $state(false);
    let checkingSelf = $state(false);
    let updatingSelf = $state(false);
    let updateError = $state('');
    let updateNotice = $state('');

    const hasChanges = $derived(JSON.stringify(draft) !== baseline);

    $effect(() => {
        dirty = hasChanges;
    });

    const themeOptions: SelectOption[] = [
        { value: 'auto', label: 'Follow system' },
        { value: 'light', label: 'Light' },
        { value: 'dark', label: 'Dark' },
    ];

    $effect(() => {
        if (!open) return;
        untrack(() => {
            draft = { ...config, theme };
            baseline = JSON.stringify(config);
            error = '';
        });
    });

    $effect(() => {
        if (!open) return;
        const current = theme;
        untrack(() => {
            draft.theme = current;
        });
    });

    function close(): void {
        if (saving) return;
        onClose();
    }

    async function save(): Promise<void> {
        if (saving || !hasChanges) return;
        saving = true;
        error = '';
        const startedAt = performance.now();
        try {
            const saved = await StewardService.SaveStewardConfig($state.snapshot(draft) as StewardConfig);
            draft = { ...saved };
            baseline = JSON.stringify(saved);
            dirty = false;
            onConfigSaved(saved);
            toast('Steward settings saved', 'success');
            await ensureMinimumBusy(startedAt);
            onClose();
        } catch (err) {
            error = errorText(err);
            toast('Could not save settings', 'danger');
            await ensureMinimumBusy(startedAt);
        } finally {
            saving = false;
        }
    }

    async function checkSelfUpdate(): Promise<void> {
        if (checkingSelf) return;
        checkingSelf = true;
        updateError = '';
        updateNotice = '';
        const startedAt = performance.now();
        try {
            const next = await StewardService.CheckSelfUpdate();
            onSnapshot(next);
            if (next.self.lastError) {
                updateError = next.self.lastError;
            } else if (next.self.available) {
                updateNotice = `Steward ${formatVersion(next.self.version ?? '')} is available.`.trim();
            } else {
                updateNotice = 'Steward is up to date.';
            }
        } catch (err) {
            updateError = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            checkingSelf = false;
        }
    }

    async function installSelfUpdate(): Promise<void> {
        if (updatingSelf) return;
        updatingSelf = true;
        updateError = '';
        updateNotice = '';
        const startedAt = performance.now();
        try {
            const result = await StewardService.InstallSelfUpdate();
            onSnapshot(result.snapshot);
            if (!result.success) {
                updateError = result.error || 'Steward update failed';
                toast('Steward update failed', 'danger');
            } else {
                toast('Steward updated — restarting', 'success');
            }
        } catch (err) {
            updateError = errorText(err);
            toast('Steward update failed', 'danger');
        } finally {
            await ensureMinimumBusy(startedAt);
            updatingSelf = false;
        }
    }

    async function openRelease(): Promise<void> {
        if (!snapshot.self.releaseUrl) return;
        try {
            await StewardService.OpenURL(snapshot.self.releaseUrl);
        } catch (err) {
            toast(errorText(err), 'danger');
        }
    }

    async function refreshInfo(): Promise<void> {
        if (refreshing) return;
        refreshing = true;
        const startedAt = performance.now();
        try {
            await onInfoRefresh();
            await ensureMinimumBusy(startedAt);
            toast('Environment refreshed', 'info');
        } finally {
            refreshing = false;
        }
    }
</script>

<Dialog
    {open}
    title="Settings"
    description="Steward's own configuration and runtime environment."
    width="700px"
    onClose={close}
>
    {#snippet footer()}
        <Button variant="ghost" disabled={saving} onclick={close}>Cancel</Button>
        <Button variant="primary" loading={saving} disabled={!hasChanges} onclick={save}>
            <Icon name="check" size={14} />
            Save settings
        </Button>
    {/snippet}

    <div class="settings-dialog">
        {#if error}
            <Alert tone="danger" title="Could not save settings">{error}</Alert>
        {/if}

        <section class="settings-section">
            <div class="settings-section__head">
                <div>
                    <h3>Startup &amp; updates</h3>
                    <p class="settings-path">{appInfo.configPath}</p>
                </div>
            </div>
            <div class="settings-fields">
                <Switch
                    bind:checked={draft.openGuiOnStart}
                    label="Open the window on launch"
                    description="When off, Steward starts in the tray. Without a config file the window always opens once."
                />
                <Switch
                    bind:checked={draft.checkForUpdates}
                    label="Check for updates every 6 hours"
                    description="Runs mise's global outdated check and looks up the latest Steward GitHub release."
                />
                <Switch
                    bind:checked={draft.autoStart}
                    label="Start Steward at login"
                    description="Registers a per-user autostart entry pointing at the current executable; refreshed whenever Steward starts."
                />
                <FormField label="Interface theme" forId="steward-theme">
                    <Select
                        id="steward-theme"
                        value={draft.theme}
                        options={themeOptions}
                        onchange={value => (draft.theme = value)}
                    />
                </FormField>
            </div>
        </section>

        <section class="settings-section">
            <div class="settings-section__head">
                <h3>Runtime</h3>
                <Button variant="secondary" size="sm" loading={refreshing} onclick={refreshInfo}>
                    <Icon name="refresh" size={13} />
                    Refresh info
                </Button>
            </div>
            <div class="settings-runtime">
                <div>
                    <div class="settings-label">Version</div>
                    <div class="settings-runtime__value">
                        <span class="mono">{formatVersion(appInfo.version)}</span>
                        {#if appInfo.releaseVerified}
                            <Badge tone="neutral">GitHub release</Badge>
                        {:else}
                            <Badge tone="neutral">local build</Badge>
                        {/if}
                    </div>
                </div>
                <div>
                    <div class="settings-label">mise</div>
                    <div class="settings-runtime__value">
                        {#if appInfo.miseInstalled}
                            <span class="mono">{formatVersion(appInfo.miseVersion ?? 'installed')}</span>
                        {:else}
                            <Badge tone="danger">missing</Badge>
                        {/if}
                    </div>
                </div>
                <div>
                    <div class="settings-label">Portier</div>
                    <div class="settings-runtime__value">
                        {#if appInfo.portierInstalled}
                            <span class="mono">{formatVersion(appInfo.portierVersion ?? 'installed')}</span>
                        {:else}
                            <Badge tone="neutral">not installed</Badge>
                        {/if}
                    </div>
                </div>
            </div>
            <div class="settings-paths">
                <div class="path-line"><span class="muted">Executable</span> <span class="mono">{appInfo.executable}</span></div>
                <div class="path-line"><span class="muted">Config</span> <span class="mono">{appInfo.configPath}</span></div>
                <div class="path-line"><span class="muted">Platform</span> <span class="mono">{appInfo.os}/{appInfo.arch}</span></div>
                {#if appInfo.portierBinary}
                    <div class="path-line"><span class="muted">Portier binary</span> <span class="mono">{appInfo.portierBinary}</span></div>
                {/if}
            </div>
        </section>

        <section class="settings-section">
            <div class="settings-section__head">
                <h3>Installation &amp; self update</h3>
                <div class="settings-self-update__status">
                    {#if snapshot.self.available}
                        <Badge tone="accent">Update available</Badge>
                    {:else if snapshot.self.lastCheck && !snapshot.self.lastError}
                        <Badge tone="success">Up to date</Badge>
                    {:else}
                        <Badge>Not checked yet</Badge>
                    {/if}
                </div>
            </div>
            <div class="settings-self-update">
                <p class="settings-text">
                    {#if snapshot.self.available}
                        Steward {formatVersion(snapshot.self.version ?? '')} is available. The update is downloaded from
                        GitHub Releases, replaced in place, and restarts Steward with the tray.
                    {:else if appInfo.releaseVerified}
                        Steward was installed from a GitHub release. The regular check looks for a newer release; none is
                        available right now.
                    {:else}
                        This build is not a published GitHub release. The regular check still looks for newer releases on
                        GitHub; none is available right now.
                    {/if}
                </p>
                <span class="settings-self-update__meta">
                    Last checked {formatRelativeTime(snapshot.self.lastCheck)}
                </span>
                {#if snapshot.self.lastError}
                    <Alert tone="warning" title="Update check reported a problem">
                        {snapshot.self.lastError}
                    </Alert>
                {/if}
                {#if updateNotice}
                    <Alert tone="info">{updateNotice}</Alert>
                {/if}
                {#if snapshot.self.available}
                    {#if snapshot.self.notes}
                        <pre class="settings-release-notes">{snapshot.self.notes}</pre>
                    {/if}
                {/if}
                <div class="settings-self-update__actions">
                    {#if snapshot.self.available}
                        <Button
                            loading={updatingSelf}
                            variant="primary"
                            size="sm"
                            disabled={checkingSelf}
                            onclick={installSelfUpdate}
                        >
                            <Icon name="download" size={14} />
                            Install {formatVersion(snapshot.self.version ?? '')}
                        </Button>
                        {#if snapshot.self.releaseUrl}
                            <Button variant="secondary" size="sm" onclick={openRelease}>
                                <Icon name="external" size={14} />
                                Release
                            </Button>
                        {/if}
                    {/if}
                    <Button
                        variant="secondary"
                        size="sm"
                        loading={checkingSelf}
                        disabled={updatingSelf}
                        onclick={() => void checkSelfUpdate()}
                    >
                        <Icon name="refresh" size={13} />
                        Check now
                    </Button>
                </div>
                {#if updateError}
                    <Alert tone="danger" title="Steward update failed">{updateError}</Alert>
                {/if}
            </div>
        </section>
    </div>
</Dialog>

<style>
    .settings-dialog {
        display: flex;
        flex-direction: column;
        gap: 16px;
    }

    .settings-section {
        min-width: 0;
    }

    .settings-section + .settings-section {
        padding-top: 16px;
        border-top: 1px solid var(--tr-line);
    }

    .settings-section__head {
        display: flex;
        align-items: flex-start;
        justify-content: space-between;
        gap: 12px;
        margin-bottom: 10px;
    }

    .settings-section h3 {
        margin: 0;
        color: var(--tr-ink);
        font-size: 13px;
        font-weight: 600;
        line-height: 1.3;
    }

    .settings-path {
        margin: 3px 0 0;
        color: var(--tr-muted);
        font-family: var(--tr-font-mono);
        font-size: 11px;
        overflow-wrap: anywhere;
    }

    .settings-fields {
        display: flex;
        flex-direction: column;
        gap: 14px;
    }

    .settings-runtime {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
        gap: 12px;
    }

    .settings-label {
        margin-bottom: 4px;
        color: var(--tr-faint);
        font-size: 10px;
        font-weight: 650;
        letter-spacing: 0.07em;
        text-transform: uppercase;
    }

    .settings-runtime__value {
        display: flex;
        align-items: center;
        gap: 6px;
        min-height: 21px;
    }

    .settings-runtime__value .mono {
        line-height: 1;
    }


    .settings-paths {
        display: flex;
        flex-direction: column;
        gap: 6px;
        margin-top: 14px;
        padding-top: 12px;
        border-top: 1px solid var(--tr-line);
    }

    .settings-text {
        margin: 0;
        color: var(--tr-muted);
        font-size: 12.5px;
        line-height: 1.55;
    }

    .settings-self-update {
        display: flex;
        flex-direction: column;
        gap: 10px;
    }

    .settings-self-update__status {
        display: flex;
        align-items: center;
        flex: none;
    }

    .settings-self-update__meta {
        color: var(--tr-faint);
        font-size: 11px;
    }

    .settings-self-update__actions {
        display: flex;
        align-items: center;
        flex-wrap: wrap;
        gap: 8px;
    }

    .settings-release-notes {
        max-width: 62ch;
        max-height: 120px;
        margin: 0;
        padding: 8px 10px;
        overflow: auto;
        border: 1px solid var(--tr-line);
        border-radius: var(--tr-radius-sm);
        background: var(--tr-bg);
        color: var(--tr-ink-2);
        font-family: var(--tr-font-mono);
        font-size: 11px;
        line-height: 1.5;
        white-space: pre-wrap;
        overflow-wrap: anywhere;
    }
</style>
