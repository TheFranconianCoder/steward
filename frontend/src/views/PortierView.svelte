<script lang="ts">
    import { onMount } from 'svelte';

    import {
        Alert,
        Badge,
        Button,
        Card,
        ConfirmDialog,
        EmptyState,
        FormField,
        Icon,
        IconButton,
        Input,
        PageHeader,
        Select,
        Spinner,
        Switch,
        toast,
        type SelectOption,
    } from 'tool-roll';

    import { errorText, StewardService } from '../lib/api';
    import { formatVersion } from '../lib/format';
    import {
        defaultPortierMiseRunner,
        normalizePortierApp,
        normalizePortierStatus,
        type EditablePortierApp,
        type PortierConfig,
        type PortierStatusApp,
        type ViewPortierStatus,
    } from '../lib/models';
    import { ensureMinimumBusy } from '../lib/timing';
    import PortierAppEditor from './PortierAppEditor.svelte';

    interface Props {
        onInfoRefresh?: () => void;
        deleteConfirmOpen?: boolean;
        onOpenDeleteConfirm?: () => void;
        onCloseDeleteConfirm?: () => void;
        pageDirty?: boolean;
    }

    let {
        onInfoRefresh,
        deleteConfirmOpen = false,
        onOpenDeleteConfirm,
        onCloseDeleteConfirm,
        pageDirty = $bindable(false),
    }: Props = $props();

    let status = $state<ViewPortierStatus | null>(null);
    let config = $state<PortierConfig | null>(null);
    let configBaseline = $state('');
    let apps = $state<EditablePortierApp[]>([]);
    let selectedKey = $state('');
    let newApp = $state<EditablePortierApp | null>(null);
    let loading = $state(true);
    let error = $state('');
    let appsError = $state('');
    let operationError = $state('');
    let refreshingStatus = $state(false);
    let savingConfig = $state(false);
    let savingApp = $state(false);
    let installing = $state(false);
    let restartingDaemon = $state(false);
    let busyStatus = $state<Record<string, boolean>>({});
    let busyApp = $state('');
    let baselines = $state<Record<string, string>>({});

    const logLevels: SelectOption[] = [
        { value: 'debug', label: 'debug' },
        { value: 'info', label: 'info' },
        { value: 'warn', label: 'warn' },
        { value: 'error', label: 'error' },
    ];

    const selectedApp = $derived(
        selectedKey === '__new__'
            ? newApp
            : (apps.find(app => app.path === selectedKey) ?? null)
    );
    const isNew = $derived(selectedKey === '__new__');
    const statusBusy = $derived(Object.values(busyStatus).some(Boolean));
    const dirty = $derived(
        Boolean(selectedApp) && serializeApp(selectedApp as EditablePortierApp) !== (baselines[selectedKey] ?? '')
    );
    const configDirty = $derived(
        Boolean(config) &&
            (!config!.exists || serializeConfig(config as PortierConfig) !== configBaseline)
    );
    const appsDirty = $derived(
        apps.some(app => serializeApp(app) !== (baselines[app.path] ?? '')) ||
            (newApp !== null && serializeApp(newApp) !== (baselines['__new__'] ?? ''))
    );
    const pageHasChanges = $derived(configDirty || appsDirty);

    $effect(() => {
        pageDirty = pageHasChanges;
    });

    function serializeApp(app: EditablePortierApp): string {
        const { path: _path, ...editable } = app;
        return JSON.stringify(editable);
    }

    function serializeConfig(cfg: PortierConfig): string {
        const { path: _path, exists: _exists, error: _error, ...editable } = cfg;
        return JSON.stringify(editable);
    }

    onMount(() => {
        void loadAll();
    });

    async function loadAll(): Promise<void> {
        loading = true;
        error = '';
        appsError = '';
        try {
            status = normalizePortierStatus(await StewardService.GetPortierStatus());
            config = await StewardService.GetPortierConfig();
            configBaseline = serializeConfig(config);
        } catch (err) {
            error = errorText(err);
        }
        try {
            apps = ((await StewardService.ListPortierApps()) ?? []).map(normalizePortierApp);
            baselines = Object.fromEntries(apps.map(app => [app.path, serializeApp(app)]));
            if (!apps.some(app => app.path === selectedKey) && selectedKey !== '__new__') {
                selectedKey = apps[0]?.path ?? '';
            }
        } catch (err) {
            appsError = errorText(err);
        }
        loading = false;
    }

    async function refreshStatus(): Promise<void> {
        if (refreshingStatus) return;
        refreshingStatus = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            status = normalizePortierStatus(await StewardService.GetPortierStatus());
        } catch (err) {
            operationError = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            refreshingStatus = false;
        }
    }

    async function installPortier(): Promise<void> {
        if (installing) return;
        installing = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            status = normalizePortierStatus(await StewardService.InstallPortier());
            toast('Portier installed through mise', 'success');
            onInfoRefresh?.();
            config = await StewardService.GetPortierConfig();
            configBaseline = serializeConfig(config);
            apps = ((await StewardService.ListPortierApps()) ?? []).map(normalizePortierApp);
            baselines = Object.fromEntries(apps.map(app => [app.path, serializeApp(app)]));
            if (!selectedKey && apps.length > 0) selectedKey = apps[0].path;
        } catch (err) {
            operationError = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            installing = false;
        }
    }

    async function saveConfig(): Promise<void> {
        if (!config || savingConfig || !configDirty) return;
        savingConfig = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            const saved = await StewardService.SavePortierConfig($state.snapshot(config) as PortierConfig);
            config = saved;
            configBaseline = serializeConfig(saved);
            toast('Portier config saved', 'success');
        } catch (err) {
            operationError = errorText(err);
            toast('Could not save Portier config', 'danger');
        } finally {
            await ensureMinimumBusy(startedAt);
            savingConfig = false;
        }
    }

    async function restartDaemon(): Promise<void> {
        if (restartingDaemon) return;
        restartingDaemon = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            status = normalizePortierStatus(await StewardService.RestartPortierDaemon());
            toast('Portier daemon restarted', 'success');
        } catch (err) {
            operationError = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            restartingDaemon = false;
        }
    }

    async function controlApp(action: string, name: string): Promise<void> {
        busyApp = `${action}:${name}`;
        operationError = '';
        try {
            status = normalizePortierStatus(await StewardService.ControlPortierApp(action, name));
            toast(`${name}: ${action.replace('-app', '')} requested`, 'info');
        } catch (err) {
            operationError = errorText(err);
        } finally {
            busyApp = '';
        }
    }

    async function openApp(name: string): Promise<void> {
        busyApp = `open:${name}`;
        operationError = '';
        try {
            const url = await StewardService.OpenPortierApp(name);
            toast(`Opening ${url}`, 'info');
            status = normalizePortierStatus(await StewardService.GetPortierStatus());
        } catch (err) {
            operationError = errorText(err);
        } finally {
            busyApp = '';
        }
    }

    function stateTone(state: string): 'success' | 'danger' | 'accent' | 'neutral' {
        switch (state) {
            case 'running':
                return 'success';
            case 'failed':
                return 'danger';
            case 'starting':
            case 'stopping':
                return 'accent';
            default:
                return 'neutral';
        }
    }

    function defaultApp(): EditablePortierApp {
        return {
            path: '',
            name: '',
            contract: 1,
            runner: 'command',
            command: '',
            mise: defaultPortierMiseRunner(),
            args: [],
            cwd: '',
            origin: '',
            mode: 'lazy',
            transport: 'auto',
            health: '/api/v1/status',
            quit: '/api/v1/quit',
            openPath: '/',
            minPortier: '',
            env: [],
        };
    }

    function startNewApp(): void {
        newApp = defaultApp();
        baselines = { ...baselines, __new__: serializeApp(newApp) };
        selectedKey = '__new__';
        appsError = '';
    }

    function cancelNewApp(): void {
        newApp = null;
        const { __new__: _discard, ...rest } = baselines;
        baselines = rest;
        selectedKey = apps[0]?.path ?? '';
    }

    async function saveApp(): Promise<void> {
        if (!selectedApp || savingApp) return;
        savingApp = true;
        appsError = '';
        operationError = '';
        const startedAt = performance.now();
        try {
            const payload = $state.snapshot(selectedApp) as EditablePortierApp;
            const saved = normalizePortierApp(await StewardService.SavePortierApp(payload));
            if (isNew) {
                apps = [...apps, saved].sort((a, b) => a.name.localeCompare(b.name));
            } else {
                apps = apps.map(app => (app.path === saved.path ? saved : app));
            }
            newApp = null;
            const { __new__: _discard, ...rest } = baselines;
            baselines = { ...rest, [saved.path]: serializeApp(saved) };
            selectedKey = saved.path;
            toast(`${saved.name} manifest saved`, 'success');
        } catch (err) {
            appsError = errorText(err);
            toast('Could not save app manifest', 'danger');
        } finally {
            await ensureMinimumBusy(startedAt);
            savingApp = false;
        }
    }

    function requestDeleteApp(): void {
        if (!selectedApp || isNew || savingApp) return;
        onOpenDeleteConfirm?.();
    }

    async function deleteApp(): Promise<void> {
        if (!selectedApp || isNew) return;
        onCloseDeleteConfirm?.();
        savingApp = true;
        appsError = '';
        const startedAt = performance.now();
        try {
            await StewardService.DeletePortierApp(selectedApp.path);
            const removed = selectedApp.path;
            apps = apps.filter(app => app.path !== removed);
            const { [removed]: _gone, ...rest } = baselines;
            baselines = rest;
            selectedKey = apps[0]?.path ?? '';
            toast('Manifest deleted', 'success');
        } catch (err) {
            appsError = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            savingApp = false;
        }
    }

    async function withStatus(key: string, action: () => Promise<void>): Promise<void> {
        busyStatus = { ...busyStatus, [key]: true };
        try {
            await action();
        } finally {
            const next = { ...busyStatus };
            delete next[key];
            busyStatus = next;
        }
    }

    function openRepo(): void {
        void StewardService.OpenURL('https://github.com/TheFranconianCoder/portier');
    }

    function statusAction(action: string, app: PortierStatusApp): void {
        void withStatus(`${action}:${app.name}`, () => controlApp(action, app.name));
    }
</script>

<div class="page">
    <PageHeader
        eyebrow="Local app supervisor"
        title="Portier"
        description="Daemon settings, registered app status and editable app manifests. Portier owns origins and lifecycle; Steward only edits its local config and starts apps by opening their URL."
    >
        {#snippet actions()}
            {#if status?.installed}
                <Button variant="secondary" loading={refreshingStatus} onclick={refreshStatus}>
                    <Icon name="refresh" size={14} />
                    Refresh status
                </Button>
                <Button variant="secondary" loading={restartingDaemon} onclick={restartDaemon}>
                    Restart daemon
                </Button>
            {/if}
        {/snippet}
    </PageHeader>

    {#if operationError}
        <div style="margin-bottom: 14px;">
            <Alert tone="danger" title="Portier operation failed">{operationError}</Alert>
        </div>
    {/if}
    {#if error}
        <div style="margin-bottom: 14px;">
            <Alert tone="danger" title="Could not load Portier state">{error}</Alert>
        </div>
    {/if}

    {#if loading}
        <Card><p class="empty-line">Loading Portier state…</p></Card>
    {:else if !status?.installed}
        <Card title="Portier is not installed" description="Portier is optional for Steward, but needed for app supervision.">
            <Alert tone="warning" title="portier binary not found">
                Install Portier through mise's github backend to manage app manifests, status and URL launches here.
            </Alert>
            <div class="row" style="margin-top: 14px;">
                <Button variant="primary" loading={installing} onclick={installPortier}>
                    <Icon name="download" size={14} />
                    Install Portier with mise
                </Button>
                <Button variant="secondary" onclick={openRepo}>
                    <Icon name="external" size={14} />
                    Portier repository
                </Button>
            </div>
        </Card>
    {:else if status && config}
        <div class="page-stack">
            <Card title="Daemon status" description={status.binary || 'portier'}>
                {#snippet actions()}
                    {#if status!.daemonRunning}
                        <Badge tone="success">Running</Badge>
                        {#if status!.version}
                            <span class="mono">{formatVersion(status!.version)}</span>
                        {/if}
                    {:else}
                        <Badge tone="warning">Not reachable</Badge>
                    {/if}
                {/snippet}
                {#if !status.daemonRunning}
                    <Alert tone="warning" title="The Portier daemon is not running">
                        {status.error || 'Start the Portier agent or restart it to see live app state.'}
                    </Alert>
                {/if}
                <div class="status-list" style="margin-top: {status.daemonRunning ? '0' : '12px'};">
                    {#if status.apps.length === 0}
                        <p class="empty-line">
                            {status.daemonRunning ? 'No apps are registered with the daemon yet.' : 'No live app state available.'}
                        </p>
                    {:else}
                        {#each status.apps as app (app.name)}
                            <div class="status-app">
                                <div class="status-app__main">
                                    <div class="status-app__title">
                                        <span>{app.name}</span>
                                        <Badge tone={stateTone(app.state)}>{app.state}</Badge>
                                        <Badge tone="neutral">{app.mode}</Badge>
                                        {#if app.miseTool}
                                            <Badge tone="info" mono>mise:{app.miseTool}</Badge>
                                        {/if}
                                    </div>
                                    <div class="status-app__meta">
                                        {#if app.origin}
                                            <span class="mono">{app.origin}</span>
                                        {/if}
                                        <span class="mono">{app.transport}</span>
                                        {#if app.pid > 0}<span class="mono">PID {app.pid}</span>{/if}
                                        {#if app.restarts > 0}<span class="mono">{app.restarts} restarts</span>{/if}
                                        {#if app.appVersion}<span class="mono">{formatVersion(app.appVersion)}</span>{/if}
                                    </div>
                                    {#if app.lastError}
                                        <div class="mono" style="color: var(--tr-danger);">{app.lastError}</div>
                                    {/if}
                                </div>
                                <div class="status-app__actions">
                                    <IconButton
                                        icon="external"
                                        label={`Open ${app.name} URL`}
                                        variant="bordered"
                                        size="sm"
                                        disabled={busyApp !== '' || statusBusy}
                                        onclick={() => openApp(app.name)}
                                    />
                                    <IconButton
                                        icon="play"
                                        label={`Start ${app.name}`}
                                        variant="bordered"
                                        size="sm"
                                        disabled={busyApp !== '' || statusBusy}
                                        onclick={() => statusAction('start', app)}
                                    />
                                    <IconButton
                                        icon="pause"
                                        label={`Stop ${app.name}`}
                                        variant="bordered"
                                        size="sm"
                                        disabled={busyApp !== '' || statusBusy}
                                        onclick={() => statusAction('stop', app)}
                                    />
                                    <IconButton
                                        icon="refresh"
                                        label={`Restart ${app.name}`}
                                        variant="bordered"
                                        size="sm"
                                        disabled={busyApp !== '' || statusBusy}
                                        onclick={() => statusAction('restart-app', app)}
                                    />
                                </div>
                            </div>
                        {/each}
                    {/if}
                </div>
            </Card>

            <Card title="Daemon configuration" description={config.path}>
                {#if config.error}
                    <Alert tone="danger" title="config.yaml could not be parsed">{config.error}</Alert>
                {:else if !config.exists}
                    <Alert tone="info" title="No config.yaml yet">
                        Defaults are shown. Saving creates <code>{config.path}</code>.
                    </Alert>
                {/if}
                <div class="form-grid" style="margin-top: 12px;">
                    <FormField label="Default IP" forId="portier-default-ip" hint="Loopback address for new origins">
                        <Input id="portier-default-ip" mono bind:value={config.defaultIp} disabled={savingConfig} />
                    </FormField>
                    <FormField label="Log level" forId="portier-log-level">
                        <Select
                            id="portier-log-level"
                            value={config.logLevel}
                            options={logLevels}
                            onchange={value => (config!.logLevel = value)}
                            disabled={savingConfig}
                        />
                    </FormField>
                    <FormField label="Port min" forId="portier-port-min">
                        <Input
                            id="portier-port-min"
                            type="number"
                            mono
                            value={String(config.portMin)}
                            oninput={value => (config!.portMin = Number.parseInt(value || '0', 10) || 0)}
                            disabled={savingConfig}
                        />
                    </FormField>
                    <FormField label="Port max" forId="portier-port-max">
                        <Input
                            id="portier-port-max"
                            type="number"
                            mono
                            value={String(config.portMax)}
                            oninput={value => (config!.portMax = Number.parseInt(value || '0', 10) || 0)}
                            disabled={savingConfig}
                        />
                    </FormField>
                    <FormField label="Start timeout" forId="portier-start-timeout">
                        <Input id="portier-start-timeout" mono bind:value={config.startTimeout} disabled={savingConfig} />
                    </FormField>
                    <FormField label="Stop timeout" forId="portier-stop-timeout">
                        <Input id="portier-stop-timeout" mono bind:value={config.stopTimeout} disabled={savingConfig} />
                    </FormField>
                    <FormField label="Idle timeout" forId="portier-idle-timeout">
                        <Input id="portier-idle-timeout" mono bind:value={config.idleTimeout} disabled={savingConfig} />
                    </FormField>
                    <div class="span-all">
                        <Switch
                            bind:checked={config.allowNonLoopback}
                            label="Allow non-loopback binding"
                            description="Exposes every proxied app to the network. Keep off for a desktop agent."
                        />
                    </div>
                </div>
                <div class="row" style="margin-top: 14px;">
                    <Button
                        variant="primary"
                        loading={savingConfig}
                        disabled={!configDirty}
                        onclick={saveConfig}
                    >
                        <Icon name="check" size={14} />
                        Save Portier config
                    </Button>
                </div>
            </Card>

            <Card title="App manifests" description="Editable files under configDir/apps">
                {#snippet actions()}
                    <Button size="sm" variant="secondary" onclick={startNewApp} disabled={savingApp}>
                        <Icon name="plus" size={13} />
                        New manifest
                    </Button>
                {/snippet}
                {#if appsError}
                    <Alert tone="danger" title="Manifest error">{appsError}</Alert>
                {/if}
                {#if apps.length === 0 && !isNew}
                    <EmptyState
                        icon="activity"
                        title="No Portier app manifests"
                        text="Create a manifest to describe an app's command, args, env and lifecycle for Portier."
                    >
                        <Button variant="primary" onclick={startNewApp}>
                            <Icon name="plus" size={14} />
                            Add first manifest
                        </Button>
                    </EmptyState>
                {:else}
                    <div class="row">
                        {#each apps as app (app.path)}
                            <Button
                                size="sm"
                                variant={selectedKey === app.path ? 'primary' : 'secondary'}
                                onclick={() => {
                                    selectedKey = app.path;
                                    newApp = null;
                                    appsError = '';
                                }}
                            >
                                {app.name}
                            </Button>
                        {/each}
                        {#if isNew}
                            <Badge tone="accent">new manifest</Badge>
                        {/if}
                    </div>
                {/if}
            </Card>

            {#if selectedApp}
                {#key selectedKey}
                    <PortierAppEditor
                        app={selectedApp}
                        {isNew}
                        {dirty}
                        saving={savingApp}
                        onSave={saveApp}
                        onDelete={isNew ? undefined : requestDeleteApp}
                        onCancel={isNew ? cancelNewApp : undefined}
                    />
                {/key}
            {/if}
        </div>
    {/if}
</div>

<ConfirmDialog
    open={deleteConfirmOpen}
    title="Delete app manifest?"
    message={`Delete the Portier manifest for ${selectedApp?.name ?? 'this app'}? This removes the manifest file and cannot be undone.`}
    confirmLabel="Delete manifest"
    cancelLabel="Cancel"
    tone="danger"
    onConfirm={() => void deleteApp()}
    onClose={() => onCloseDeleteConfirm?.()}
/>
