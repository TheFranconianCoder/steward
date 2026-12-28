<script lang="ts">
    import { onMount } from 'svelte';

    import {
        Alert,
        Badge,
        Button,
        Card,
        Dialog,
        EmptyState,
        FormField,
        Icon,
        IconButton,
        Input,
        PageHeader,
        SearchInput,
        Segmented,
        Select,
        Spinner,
        Stat,
        Tooltip,
        toast,
        type SegmentOption,
        type SelectOption,
    } from 'tool-roll';

    import { errorText, StewardService } from '../lib/api';
    import { formatRelativeTime, formatVersion } from '../lib/format';
    import type { AppInfo, PackageSnapshot, PackageTool } from '../lib/models';
    import { ensureMinimumBusy } from '../lib/timing';

    interface Props {
        appInfo: AppInfo;
        snapshot: PackageSnapshot;
        onSnapshot: (snapshot: PackageSnapshot) => void;
        onInfo: (info: AppInfo) => void;
        registerOpen?: boolean;
        onOpenRegister?: () => void;
        onCloseRegister?: () => void;
    }

    let {
        appInfo,
        snapshot,
        onSnapshot,
        onInfo,
        registerOpen = false,
        onOpenRegister,
        onCloseRegister,
    }: Props = $props();

    let checking = $state(false);
    let installingMise = $state(false);
    let updatingAll = $state(false);
    let updatingTool = $state('');
    let operationError = $state('');
    let operationWarning = $state('');

    let toolFilter = $state('all');
    let toolNameFilter = $state('');
    let now = $state(Date.now());
    let toolListElement: HTMLDivElement | undefined = $state();
    let stackedToolRows = $state(false);
    let compactToolBadges = $state<Record<string, { portier: boolean; status: boolean }>>({});

    const NAME_COLUMN_MIN = 200;
    const NAME_COLUMN_MAX = 320;
    const NAME_COLUMN_RATIO = 0.31;
    const VERSION_COLUMN_MIN = 124;
    const ACTION_COLUMN_MIN = 104;
    const ROW_GAP = 10;
    const CONTENT_GAP = 10;
    const ROW_PADDING_X = 16;
    const STATUS_DOT_SIZE = 8;

    let registerTool = $state<PackageTool | null>(null);
    let registerName = $state('');
    let registerArgs = $state('serve');
    let registerMode = $state('lazy');
    let registerBusy = $state(false);
    let registerError = $state('');
    let registerNative = $state(false);
    let registerChecking = $state(false);

    const registerModeOptions: SelectOption[] = [
        { value: 'lazy', label: 'lazy — start on demand' },
        { value: 'eager', label: 'eager — start at login' },
    ];

    const tools = $derived(snapshot.tools ?? []);
    const toolRows = $derived(tools.map(tool => ({ tool, state: toolState(tool) })));
    const toolCounts = $derived({
        all: toolRows.length,
        updates: toolRows.filter(row => row.tool.hasUpdate).length,
        portier: toolRows.filter(row => row.tool.portierManaged).length,
    });
    const filterOptions = $derived<SegmentOption[]>([
        { value: 'all', label: `All ${toolCounts.all}` },
        { value: 'updates', label: `Updates ${toolCounts.updates}` },
        { value: 'portier', label: `Portier ${toolCounts.portier}` },
    ]);
    const filteredToolRows = $derived.by(() => {
        const query = toolNameFilter.trim().toLowerCase();
        return toolRows.filter(row => {
            if (toolFilter === 'updates' && !row.tool.hasUpdate) return false;
            if (toolFilter === 'portier' && !row.tool.portierManaged) return false;
            return !query || row.tool.name.toLowerCase().includes(query);
        });
    });

    onMount(() => {
        const timer = setInterval(() => {
            now = Date.now();
        }, 30_000);
        return () => clearInterval(timer);
    });

    function portierTooltip(tool: PackageTool): string {
        const apps = tool.portierApps ?? [];

        return `Managed by Portier app${apps.length === 1 ? '' : 's'}: ${apps.join(', ')}`;
    }

    function toolState(tool: PackageTool): { label: string; tone: 'accent' | 'warning' | 'success' | 'neutral' } {
        if (!tool.installed) return { label: 'Missing', tone: 'warning' };
        if (tool.hasUpdate) return { label: 'Update available', tone: 'accent' };
        return { label: 'Up to date', tone: 'success' };
    }

    async function checkNow(silent = false): Promise<void> {
        if (checking) return;
        checking = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            const next = await StewardService.CheckUpdates();
            onSnapshot(next);
            if (!silent) {
                toast(
                    next.updateCount > 0 ? `${next.updateCount} update(s) available` : 'Everything is up to date',
                    next.lastError ? 'warning' : 'info'
                );
            }
        } catch (error) {
            operationError = errorText(error);
        } finally {
            await ensureMinimumBusy(startedAt);
            checking = false;
        }
    }

    async function installMise(): Promise<void> {
        if (installingMise) return;
        installingMise = true;
        operationError = '';
        const startedAt = performance.now();
        try {
            const info = await StewardService.InstallMise();
            onInfo(info);
            toast('mise installed', 'success');
            await checkNow(true);
        } catch (error) {
            operationError = errorText(error);
        } finally {
            await ensureMinimumBusy(startedAt);
            installingMise = false;
        }
    }

    async function updateTool(tool: string): Promise<void> {
        if (updatingTool || updatingAll) return;
        updatingTool = tool;
        operationError = '';
        operationWarning = '';
        const startedAt = performance.now();
        try {
            const result = await StewardService.UpdateTool(tool);
            onSnapshot(result.snapshot);
            if (!result.success) {
                operationError = result.error || 'Update failed';
                toast(`Update of ${tool} failed`, 'danger');
            } else {
                toast(`${tool} updated`, 'success');
            }
        } catch (error) {
            operationError = errorText(error);
        } finally {
            await ensureMinimumBusy(startedAt);
            updatingTool = '';
        }
    }

    async function updateAll(): Promise<void> {
        if (updatingAll || updatingTool) return;
        updatingAll = true;
        operationError = '';
        operationWarning = '';
        const startedAt = performance.now();
        try {
            const result = await StewardService.UpdateAllTools();
            onSnapshot(result.snapshot);
            if (!result.success) {
                operationError = result.error || 'Update failed';
                toast('Updating tools failed', 'danger');
            } else {
                toast('Global tools updated', 'success');
            }
        } catch (error) {
            operationError = errorText(error);
        } finally {
            await ensureMinimumBusy(startedAt);
            updatingAll = false;
        }
    }

    function openRegister(tool: PackageTool): void {
        registerTool = tool;
        registerName = tool.name;
        registerArgs = 'serve';
        registerMode = 'lazy';
        registerError = '';
        registerNative = false;
        registerChecking = true;
        onOpenRegister?.();
        void StewardService.CheckNativePortierTool(tool.name)
            .then(value => {
                if (registerTool?.name === tool.name) registerNative = value;
            })
            .catch(() => {})
            .finally(() => {
                if (registerTool?.name === tool.name) registerChecking = false;
            });
    }

    function closeRegister(): void {
        if (registerBusy) return;
        onCloseRegister?.();
    }

    async function registerInPortier(): Promise<void> {
        if (!registerTool || registerBusy) return;
        registerBusy = true;
        registerError = '';
        const startedAt = performance.now();
        try {
            const args =
                registerNative || !registerArgs.trim() ? [] : registerArgs.trim().split(/\s+/);
            const result = await StewardService.RegisterToolInPortier(registerTool.name, registerName, args, registerMode);
            onSnapshot(result.snapshot);
            if (!result.success) {
                registerError = result.error || 'Registration failed';
                return;
            }
            onCloseRegister?.();
            toast(`${registerName} registered in Portier`, 'success');
        } catch (error) {
            registerError = errorText(error);
        } finally {
            await ensureMinimumBusy(startedAt);
            registerBusy = false;
        }
    }

    function flexContentWidth(element: HTMLElement, skipSelector?: string): number {
        const children = Array.from(element.children).filter(
            (child): child is HTMLElement =>
                child instanceof HTMLElement && (!skipSelector || !child.matches(skipSelector))
        );
        if (children.length === 0) return 0;
        const gap = Number.parseFloat(getComputedStyle(element).columnGap || '0') || 0;
        const width = children.reduce((sum, child) => sum + child.getBoundingClientRect().width, 0);

        return width + gap * (children.length - 1);
    }

    interface LabelWidths {
        full: number;
        portierDot: number;
        compact: number;
        hasPortier: boolean;
    }

    function badgeWidth(row: HTMLElement, selector: string): number {
        const badge = row.querySelector<HTMLElement>(`${selector} .tr-badge`);

        return badge?.getBoundingClientRect().width ?? 0;
    }

    function rowLabelWidths(row: HTMLElement): LabelWidths {
        const labels = row.querySelector<HTMLElement>('.tool-row__labels');
        if (!labels) return { full: 0, portierDot: 0, compact: 0, hasPortier: false };

        const gap = Number.parseFloat(getComputedStyle(labels).columnGap || '0') || 0;
        const hasPortier = labels.querySelector('.tool-badge--portier-label') !== null;
        const hasActive = labels.querySelector('.tool-badge--active') !== null;
        const portierLabel = hasPortier ? badgeWidth(row, '.tool-badge--portier-label') : 0;
        const statusLabel = badgeWidth(row, '.tool-badge--status-label');
        const activeLabel = hasActive ? badgeWidth(row, '.tool-badge--active') : 0;
        const sum = (parts: number[]): number =>
            parts.reduce((total, width) => total + width, 0) + gap * Math.max(0, parts.length - 1);

        const fullParts: number[] = [];
        if (hasPortier) fullParts.push(portierLabel);
        fullParts.push(statusLabel);
        if (hasActive) fullParts.push(activeLabel);

        const portierDotParts = [...fullParts];
        if (hasPortier) portierDotParts[0] = STATUS_DOT_SIZE;
        const compactParts: number[] = [];
        if (hasPortier) compactParts.push(STATUS_DOT_SIZE);
        compactParts.push(STATUS_DOT_SIZE);
        if (hasActive) compactParts.push(activeLabel);

        return {
            full: sum(fullParts),
            portierDot: sum(portierDotParts),
            compact: sum(compactParts),
            hasPortier,
        };
    }

    function chooseBadgeMode(widths: LabelWidths, available: number): { portier: boolean; status: boolean } {
        if (widths.full <= available + 0.5) return { portier: false, status: false };
        if (widths.hasPortier && widths.portierDot <= available + 0.5) return { portier: true, status: false };

        return { portier: widths.hasPortier, status: true };
    }

    function sameBadgeModes(
        a: Record<string, { portier: boolean; status: boolean }>,
        b: Record<string, { portier: boolean; status: boolean }>
    ): boolean {
        const aKeys = Object.keys(a);
        const bKeys = Object.keys(b);
        if (aKeys.length !== bKeys.length) return false;

        return aKeys.every(key => a[key]?.portier === b[key]?.portier && a[key]?.status === b[key]?.status);
    }

    let maxVersionWidth = VERSION_COLUMN_MIN;
    let maxActionWidth = ACTION_COLUMN_MIN;

    function syncToolListLayout(): void {
        const list = toolListElement;
        if (!list) return;

        const rows = Array.from(list.querySelectorAll<HTMLElement>('.tool-row:not(.tool-row--head)'));
        const showingAll = toolFilter === 'all' && toolNameFilter.trim() === '';
        let versionWidth = showingAll ? VERSION_COLUMN_MIN : maxVersionWidth;
        let actionWidth = showingAll ? ACTION_COLUMN_MIN : maxActionWidth;
        const measured = rows.map(row => {
            const versions = row.querySelector<HTMLElement>('.tool-row__versions');
            const action = row.querySelector<HTMLElement>('.tool-row__action');
            const rowVersionWidth = versions ? flexContentWidth(versions) : 0;
            const rowActionWidth = action ? flexContentWidth(action) : 0;
            versionWidth = Math.max(versionWidth, rowVersionWidth);
            actionWidth = Math.max(actionWidth, rowActionWidth);

            return {
                name: row.dataset.tool ?? '',
                versionWidth: rowVersionWidth,
                widths: rowLabelWidths(row),
            };
        });
        versionWidth = Math.max(VERSION_COLUMN_MIN, Math.ceil(versionWidth));
        actionWidth = Math.max(ACTION_COLUMN_MIN, Math.ceil(actionWidth));
        maxVersionWidth = Math.max(showingAll ? VERSION_COLUMN_MIN : maxVersionWidth, versionWidth);
        maxActionWidth = Math.max(showingAll ? ACTION_COLUMN_MIN : maxActionWidth, actionWidth);
        list.style.setProperty('--tool-version-col-width', `${versionWidth}px`);
        list.style.setProperty('--tool-action-col-width', `${actionWidth}px`);

        const rowInnerWidth = Math.max(0, list.getBoundingClientRect().width - ROW_PADDING_X);
        const nameWidth = Math.min(
            NAME_COLUMN_MAX,
            Math.max(NAME_COLUMN_MIN, rowInnerWidth * NAME_COLUMN_RATIO)
        );
        const available = measured.map(
            entry =>
                rowInnerWidth -
                nameWidth -
                actionWidth -
                entry.versionWidth -
                ROW_GAP * 2 -
                CONTENT_GAP
        );
        const needsStacked = measured.some((entry, index) => entry.widths.compact > available[index] + 0.5);
        const nextModes: Record<string, { portier: boolean; status: boolean }> = {};
        for (let index = 0; index < measured.length; index += 1) {
            const entry = measured[index];
            if (!entry.name) continue;
            const labelsWidth = needsStacked ? rowInnerWidth : available[index];
            nextModes[entry.name] = chooseBadgeMode(entry.widths, labelsWidth);
        }

        if (stackedToolRows !== needsStacked) stackedToolRows = needsStacked;
        if (!sameBadgeModes(compactToolBadges, nextModes)) compactToolBadges = nextModes;
    }

    $effect(() => {
        void filteredToolRows;
        const list = toolListElement;
        if (!list) return;

        const observer = new ResizeObserver(() => syncToolListLayout());
        observer.observe(list);
        const frame = requestAnimationFrame(() => syncToolListLayout());
        if (typeof document.fonts !== 'undefined') {
            void document.fonts.ready.then(() => syncToolListLayout());
        }

        return () => {
            cancelAnimationFrame(frame);
            observer.disconnect();
        };
    });
</script>

<div class="page">
    <PageHeader
        eyebrow="Package manager"
        title="Updates"
        description="Installed mise tools, pending upgrades and Steward's own release state — all local, with updates fetched every 6 hours."
    >
        {#snippet actions()}
            <Button variant="secondary" loading={checking} onclick={() => checkNow()}>
                <Icon name="refresh" size={14} />
                Check now
            </Button>
            {#if appInfo.miseInstalled}
                <Button
                    variant="primary"
                    loading={updatingAll}
                    disabled={checking || snapshot.updateCount === 0 || updatingTool !== ''}
                    onclick={updateAll}
                >
                    <Icon name="download" size={14} />
                    Update all
                </Button>
            {/if}
        {/snippet}
    </PageHeader>

    {#if operationError}
        <div class="page-stack" style="margin-bottom: 14px;">
            <Alert tone="danger" title="The last operation did not complete">
                {operationError}
            </Alert>
        </div>
    {:else if operationWarning}
        <div class="page-stack" style="margin-bottom: 14px;">
            <Alert tone="warning" title="Update completed with warnings">
                {operationWarning}
            </Alert>
        </div>
    {/if}

    {#if !appInfo.miseInstalled}
        <Card title="mise is required" description="Steward manages global mise tools and reads its local configs.">
            <Alert tone="warning" title="mise was not found">
                Install mise first. Steward can run the official installer for you, or you can open the installation guide.
            </Alert>
            <div class="row" style="margin-top: 14px;">
                <Button variant="primary" loading={installingMise} onclick={installMise}>
                    <Icon name="download" size={14} />
                    Install mise automatically
                </Button>
                <Button variant="secondary" onclick={() => StewardService.OpenURL(appInfo.miseInstallUrl)}>
                    <Icon name="external" size={14} />
                    Open installation guide
                </Button>
            </div>
        </Card>
    {:else}
        <div class="page-stack">
            <div class="stat-grid">
                <Stat
                    label="Installed tools"
                    value={`${tools.filter(tool => tool.installed).length}`}
                    hint={`${tools.length} requested globally`}
                    mono
                />
                <Stat
                    label="Updates"
                    value={`${snapshot.updateCount}`}
                    hint={snapshot.updateCount > 0 ? 'Ready to install' : 'Everything current'}
                    mono
                />
                <Stat label="Last checked" value={formatRelativeTime(snapshot.checkedAt, now)} hint="Every 6 hours" />
                <Stat
                    label="mise"
                    value={formatVersion(snapshot.miseVersion || appInfo.miseVersion || '—')}
                    hint="Active CLI version"
                    mono
                />
            </div>

            {#if snapshot.lastError}
                <Alert tone="warning" title="Update check reported a problem">
                    {snapshot.lastError}
                </Alert>
            {/if}

            <Card
                title="Installed tools"
                description="Global mise tools from config.toml and conf.d fragments."
            >
                {#snippet actions()}
                    {#if checking}
                        <Spinner size={14} label="Checking for updates" />
                    {/if}
                    <div class="tool-filter">
                        <SearchInput
                            bind:value={toolNameFilter}
                            placeholder="Filter tools by name…"
                            ariaLabel="Filter tools by name"
                        />
                    </div>
                    <Segmented
                        bind:value={toolFilter}
                        options={filterOptions}
                        ariaLabel="Filter installed tools"
                    />
                {/snippet}
                {#if tools.length === 0}
                    <EmptyState
                        icon="box"
                        title="No global tools yet"
                        text="Add tools in the mise Config view, or run mise use -g to request your first tool."
                    />
                {:else}
                    <div
                        class={{ 'tool-list': true, 'tool-list--stacked': stackedToolRows }}
                        bind:this={toolListElement}
                    >
                        <div class="tool-row tool-row--head">
                            <span>Tool</span>
                            <span>Version</span>
                            <span class="tool-row__head-right">Status</span>
                            <span></span>
                        </div>
                        {#if filteredToolRows.length === 0}
                            <p class="empty-line">No tools match this filter.</p>
                        {:else}
                            {#each filteredToolRows as { tool, state } (tool.name)}
                                <div
                                    class={{
                                        'tool-row': true,
                                        'tool-row--portier-dot': compactToolBadges[tool.name]?.portier ?? false,
                                        'tool-row--status-dot': compactToolBadges[tool.name]?.status ?? false,
                                    }}
                                    data-tool={tool.name}
                                >
                                    <div class="tool-row__name">
                                        <Icon name="box" size={14} />
                                        <span>{tool.name}</span>
                                    </div>
                                    <div class="tool-row__versions">
                                        {#if tool.installed}
                                            <span class="mono">{tool.current || 'installed'}</span>
                                        {:else}
                                            <span class="muted">not installed</span>
                                        {/if}
                                        {#if tool.requested && tool.requested !== tool.current}
                                            <span class="faint tool-row__requested">
                                                requested <span class="mono">{tool.requested}</span>
                                            </span>
                                        {/if}
                                        {#if tool.hasUpdate && tool.latest}
                                            <span class="tool-row__versions-next">
                                                <Icon name="arrow-right" size={12} />
                                                <span class="mono tool-row__latest">{tool.latest}</span>
                                            </span>
                                        {/if}
                                    </div>
                                    <div class="tool-row__labels">
                                        {#if tool.portierManaged}
                                            <span class="tool-badge tool-badge--portier-label">
                                                <Tooltip text={portierTooltip(tool)}>
                                                    <Badge tone="info">Portier</Badge>
                                                </Tooltip>
                                            </span>
                                            <span class="tool-badge tool-badge--portier-dot">
                                                <Tooltip text={portierTooltip(tool)}>
                                                    <button
                                                        type="button"
                                                        class="tool-status-dot tool-status-dot--info"
                                                        aria-label={portierTooltip(tool)}
                                                    ></button>
                                                </Tooltip>
                                            </span>
                                        {/if}
                                        <span class="tool-badge tool-badge--status-label">
                                            <Badge tone={state.tone}>{state.label}</Badge>
                                        </span>
                                        <span class="tool-badge tool-badge--status-dot">
                                            <Tooltip text={state.label}>
                                                <button
                                                    type="button"
                                                    class={`tool-status-dot tool-status-dot--${state.tone}`}
                                                    aria-label={state.label}
                                                ></button>
                                            </Tooltip>
                                        </span>
                                        {#if tool.active}
                                            <span class="tool-badge tool-badge--active">
                                                <Badge tone="neutral">active</Badge>
                                            </span>
                                        {/if}
                                    </div>
                                    <div class="tool-row__action">
                                        {#if appInfo.portierInstalled && !tool.portierManaged}
                                            <Tooltip text={`Register ${tool.name} in Portier`}>
                                                <IconButton
                                                    icon="activity"
                                                    label={`Register ${tool.name} in Portier`}
                                                    variant="bordered"
                                                    size="sm"
                                                    disabled={updatingAll || updatingTool !== ''}
                                                    onclick={() => openRegister(tool)}
                                                />
                                            </Tooltip>
                                        {/if}
                                        {#if tool.hasUpdate}
                                            <Tooltip text={tool.installed ? `Update ${tool.name}` : `Install ${tool.name}`}>
                                                <IconButton
                                                    icon="download"
                                                    label={tool.installed ? `Update ${tool.name}` : `Install ${tool.name}`}
                                                    variant="bordered"
                                                    size="sm"
                                                    loading={updatingTool === tool.name}
                                                    disabled={updatingAll || (updatingTool !== '' && updatingTool !== tool.name)}
                                                    onclick={() => updateTool(tool.name)}
                                                />
                                            </Tooltip>
                                        {:else}
                                            <span class="tool-row__done" aria-hidden="true">
                                                <Icon name="check" size={13} />
                                            </span>
                                        {/if}
                                    </div>
                                </div>
                            {/each}
                        {/if}
                    </div>
                {/if}
            </Card>
        </div>
    {/if}

    <Dialog
        open={registerOpen}
        title={`Register ${registerTool?.name ?? 'tool'} in Portier`}
        description="Creates a mise-runner manifest and registers it with the Portier daemon."
        onClose={closeRegister}
    >
        <div class="page-stack">
            {#if registerError}
                <Alert tone="danger" title="Portier registration failed">
                    {registerError}
                </Alert>
            {/if}
            <div class="form-grid">
                <FormField label="App name" forId="register-portier-name" hint="Lowercase, digits and hyphens">
                    <Input
                        id="register-portier-name"
                        mono
                        bind:value={registerName}
                        disabled={registerBusy}
                    />
                </FormField>
                <FormField label="Mode" forId="register-portier-mode">
                    <Select
                        id="register-portier-mode"
                        value={registerMode}
                        options={registerModeOptions}
                        onchange={value => (registerMode = value)}
                        disabled={registerBusy}
                    />
                </FormField>
            </div>
            {#if registerChecking}
                <p class="empty-line">Checking tool's native Portier integration…</p>
            {:else if registerNative}
                <div class="callout">
                    Native Portier tool: Steward runs <code>{registerTool?.name} install</code> with
                    <code>--mise</code>, <code>--mise-tool {registerTool?.name}</code>, mode and name. The tool
                    supplies its own arguments, data directory and Portier pointer.
                </div>
            {:else}
                <FormField
                    label="Arguments"
                    forId="register-portier-args"
                    hint="Space-separated arguments; most studio apps use serve."
                >
                    <Input
                        id="register-portier-args"
                        mono
                        bind:value={registerArgs}
                        placeholder="serve"
                        disabled={registerBusy}
                    />
                </FormField>
                <div class="callout">
                    Runner: <code>mise</code> tool <code>{registerTool?.name}</code> with transport
                    <code>auto</code>, health <code>/api/v1/status</code>, quit <code>/api/v1/quit</code> and open
                    path <code>/</code>.
                </div>
            {/if}
        </div>
        {#snippet footer()}
            <Button variant="ghost" onclick={closeRegister} disabled={registerBusy}>Cancel</Button>
            <Button
                variant="primary"
                loading={registerBusy}
                disabled={registerChecking}
                onclick={registerInPortier}
            >
                <Icon name="activity" size={14} />
                Register app
            </Button>
        {/snippet}
    </Dialog>
</div>

<style>

    .tool-filter {
        width: 220px;
        max-width: 100%;
    }
</style>
