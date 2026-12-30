<script lang="ts">
    import { onMount, tick } from 'svelte';

    import { Events, Window as WailsWindow } from '@wailsio/runtime';
    import {
        Alert,
        AppLayout,
        Badge,
        Button,
        ConfirmDialog,
        SidebarNav,
        Spinner,
        ToastHost,
        toast,
        type NavItem,
        type ThemeMode,
    } from 'tool-roll';

    import { StewardRefresh } from '../bindings/events';
    import { errorText, StewardService } from './lib/api';
    import { formatVersion } from './lib/format';
    import type { AppInfo, PackageSnapshot, StewardConfig } from './lib/models';
    import MiseConfigView from './views/MiseConfigView.svelte';
    import PortierView from './views/PortierView.svelte';
    import SettingsDialog from './views/SettingsDialog.svelte';
    import UpdatesView from './views/UpdatesView.svelte';

    type ViewId = 'updates' | 'mise' | 'portier';
    type ModalId = 'settings' | 'register' | 'reload-confirm' | 'delete-confirm';
    type HistoryDirection = 'back' | 'forward';

    interface NavLocation {
        view: ViewId;
        modal: ModalId | null;
    }

    interface HistoryPayload {
        stewardNav: NavLocation;
        index: number;
    }

    const DEFAULT_VIEW: ViewId = 'updates';
    const VIEW_IDS: readonly ViewId[] = ['updates', 'mise', 'portier'];
    const MODAL_IDS: readonly ModalId[] = [
        'settings',
        'register',
        'reload-confirm',
        'delete-confirm',
    ];
    const MOUSE_BACK_EVENT = 'wails:mouse-back';
    const MOUSE_FORWARD_EVENT = 'wails:mouse-forward';

    function isViewId(value: unknown): value is ViewId {
        return typeof value === 'string' && (VIEW_IDS as readonly string[]).includes(value);
    }

    function isModalId(value: unknown): value is ModalId {
        return typeof value === 'string' && (MODAL_IDS as readonly string[]).includes(value);
    }

    function historyDirection(button: number): HistoryDirection | null {
        if (button === 3 || button === 8) return 'back';
        if (button === 4 || button === 9) return 'forward';
        return null;
    }

    let view = $state<ViewId>(DEFAULT_VIEW);
    let modal = $state<ModalId | null>(null);
    let miseDirty = $state(false);
    let portierDirty = $state(false);
    let settingsDirty = $state(false);
    let info = $state<AppInfo | null>(null);
    let snapshot = $state<PackageSnapshot | null>(null);
    let config = $state<StewardConfig | null>(null);
    let loading = $state(true);
    let bootError = $state('');
    let theme: ThemeMode = $state('auto');
    let maximized = $state(false);
    let discardOpen = $state(false);
    let discardMessage = $state('');
    let discardResolver: ((allow: boolean) => void) | null = null;
    let historyIndex = 0;
    let themeSaveQueue: Promise<void> = Promise.resolve();

    const navItems = $derived<NavItem[]>([
        {
            id: 'updates',
            label: 'Updates',
            icon: 'download',
            count: snapshot && snapshot.updateCount > 0 ? snapshot.updateCount : undefined,
        },
        { id: 'mise', label: 'mise Config', icon: 'file' },
        { id: 'portier', label: 'Portier', icon: 'activity' },
    ]);


    onMount(() => {
        void loadBootstrap();
        const initial: HistoryPayload = {
            stewardNav: { view: DEFAULT_VIEW, modal: null },
            index: 0,
        };
        historyIndex = 0;
        window.history.replaceState(initial, '');
        const cancelRefresh = Events.On(StewardRefresh, () => {
            void refreshPackages();
        });
        const cancelMouseBack = Events.On(MOUSE_BACK_EVENT, () => {
            navigateHistory('back');
        });
        const cancelMouseForward = Events.On(MOUSE_FORWARD_EVENT, () => {
            navigateHistory('forward');
        });
        const cancelMaximise = Events.On(Events.Types.Common.WindowMaximise, () => {
            maximized = true;
        });
        const cancelUnmaximise = Events.On(Events.Types.Common.WindowUnMaximise, () => {
            maximized = false;
        });
        const cancelRestore = Events.On(Events.Types.Common.WindowRestore, () => {
            maximized = false;
        });
        const cancelFullscreen = Events.On(Events.Types.Common.WindowFullscreen, () => {
            maximized = true;
        });
        const cancelUnfullscreen = Events.On(Events.Types.Common.WindowUnFullscreen, () => {
            maximized = false;
        });
        void WailsWindow.IsMaximised()
            .then(value => {
                maximized = value;
            })
            .catch(() => {
                maximized = false;
            });
        window.addEventListener('mousedown', handleHistoryMouseDown, true);
        window.addEventListener('mouseup', handleHistoryMouseUp, true);
        window.addEventListener('auxclick', handleHistoryAuxClick, true);
        window.addEventListener('popstate', handlePopState);
        return () => {
            window.removeEventListener('mousedown', handleHistoryMouseDown, true);
            window.removeEventListener('mouseup', handleHistoryMouseUp, true);
            window.removeEventListener('auxclick', handleHistoryAuxClick, true);
            window.removeEventListener('popstate', handlePopState);
            for (const cancel of [
                cancelRefresh,
                cancelMouseBack,
                cancelMouseForward,
                cancelMaximise,
                cancelUnmaximise,
                cancelRestore,
                cancelFullscreen,
                cancelUnfullscreen,
            ]) {
                if (typeof cancel === 'function') cancel();
            }
        };
    });

    function minimizeWindow(): void {
        void WailsWindow.Minimise().catch(() => {});
    }

    function toggleMaximizeWindow(): void {
        void WailsWindow.ToggleMaximise().catch(() => {});
    }

    function closeWindow(): void {
        void WailsWindow.Close().catch(() => {});
    }

    function asTheme(value: string): ThemeMode {
        return value === 'light' || value === 'dark' ? value : 'auto';
    }

    async function loadBootstrap(): Promise<void> {
        loading = true;
        bootError = '';
        try {
            const [appInfo, stewardConfig, packages] = await Promise.all([
                StewardService.GetAppInfo(),
                StewardService.GetStewardConfig(),
                StewardService.GetPackages(),
            ]);
            info = appInfo;
            config = stewardConfig;
            snapshot = packages;
            theme = asTheme(stewardConfig.theme);
        } catch (error) {
            bootError = errorText(error);
        } finally {
            loading = false;
        }
    }

    async function refreshPackages(): Promise<void> {
        try {
            snapshot = await StewardService.GetPackages();
        } catch {
            // A background tray refresh must not disrupt the open view.
        }
    }

    async function refreshInfo(): Promise<void> {
        try {
            info = await StewardService.GetAppInfo();
        } catch (error) {
            bootError = errorText(error);
        }
    }

    function handleSnapshot(next: PackageSnapshot): void {
        snapshot = next;
        if (info) {
            info = { ...info, releaseVerified: next.self.releaseVerified };
        }
    }

    function handleConfigSaved(next: StewardConfig): void {
        config = next;
        theme = asTheme(next.theme);
    }

    function openSettings(): void {
        openModal('settings');
    }

    function handleThemeChange(next: ThemeMode): void {
        theme = next;
        if (!config) return;
        const target = next;
        // Serialize writes so rapid topbar clicks cannot finish out of order and
        // leave an older theme in config.toml.
        themeSaveQueue = themeSaveQueue.then(async () => {
            const current = config;
            if (!current || current.theme === target) return;
            try {
                const saved = await StewardService.SaveStewardConfig({ ...current, theme: target });
                config = saved;
                if (theme === target) theme = asTheme(saved.theme);
            } catch (error) {
                if (theme === target) {
                    toast(`Could not save theme: ${errorText(error)}`, 'danger');
                }
            }
        });
    }

    function scrollMainToTop(): void {
        void tick().then(() => {
            const main = document.querySelector<HTMLElement>('.tr-app-layout__main');
            if (main) main.scrollTop = 0;
        });
    }

    function sameLocation(a: NavLocation, b: NavLocation): boolean {
        return a.view === b.view && a.modal === b.modal;
    }

    function applyLocation(next: NavLocation): void {
        const viewChanged = view !== next.view;
        view = next.view;
        modal = next.modal;
        if (viewChanged) scrollMainToTop();
    }

    function pushLocation(next: NavLocation): void {
        historyIndex += 1;
        const payload: HistoryPayload = { stewardNav: next, index: historyIndex };
        window.history.pushState(payload, '');
        applyLocation(next);
    }

    function openModal(id: ModalId): void {
        if (modal !== null) return;
        pushLocation({ view, modal: id });
    }

    function requestCloseModal(id: ModalId): void {
        if (modal !== id || discardOpen) return;
        const source: NavLocation = { view, modal: id };
        const target: NavLocation = { view, modal: null };
        void confirmLeave(source, target).then(allow => {
            if (!allow || modal !== id) return;
            applyLocation(target);
            window.history.back();
        });
    }

    function promptDiscard(message: string): Promise<boolean> {
        if (discardOpen) return Promise.resolve(false);
        discardMessage = message;
        discardOpen = true;
        return new Promise(resolve => {
            discardResolver = resolve;
        });
    }

    function resolveDiscard(allow: boolean): void {
        if (!discardOpen) return;
        discardOpen = false;
        const resolve = discardResolver;
        discardResolver = null;
        resolve?.(allow);
    }

    async function confirmLeave(source: NavLocation, target: NavLocation): Promise<boolean> {
        if (sameLocation(source, target)) return true;
        const leavingView = source.view !== target.view;
        let message = '';
        if (source.modal === 'settings' && target.modal !== 'settings' && settingsDirty) {
            message = 'Your changes to Steward settings have not been saved.';
        } else if (leavingView && source.view === 'mise' && miseDirty) {
            message = 'Your edits to the local mise configuration have not been saved.';
        } else if (leavingView && source.view === 'portier' && portierDirty) {
            message = 'Your edits to the Portier configuration or app manifests have not been saved.';
        }
        if (!message) return true;
        return promptDiscard(message);
    }

    function navigateHistory(direction: HistoryDirection): void {
        if (discardOpen) {
            resolveDiscard(false);
            return;
        }
        if (direction === 'back') window.history.back();
        else window.history.forward();
    }

    function preventHistoryButton(event: MouseEvent): boolean {
        if (!historyDirection(event.button)) return false;
        event.preventDefault();
        event.stopPropagation();
        return true;
    }

    function handleHistoryMouseDown(event: MouseEvent): void {
        preventHistoryButton(event);
    }

    function handleHistoryMouseUp(event: MouseEvent): void {
        const direction = historyDirection(event.button);
        if (!direction) return;
        event.preventDefault();
        event.stopPropagation();
        navigateHistory(direction);
    }

    function handleHistoryAuxClick(event: MouseEvent): void {
        preventHistoryButton(event);
    }

    function readHistoryLocation(state: unknown): { location: NavLocation; index: number } | null {
        if (!state || typeof state !== 'object') return null;
        const payload = state as { stewardNav?: unknown; index?: unknown };
        const nav = payload.stewardNav;
        if (!nav || typeof nav !== 'object') return null;
        const navRecord = nav as { view?: unknown; modal?: unknown };
        if (!isViewId(navRecord.view)) return null;
        const modalValue = navRecord.modal;
        if (modalValue !== null && !isModalId(modalValue)) return null;
        return {
            location: {
                view: navRecord.view,
                modal: modalValue === null ? null : (modalValue as ModalId),
            },
            index: typeof payload.index === 'number' ? payload.index : 0,
        };
    }

    function handlePopState(event: PopStateEvent): void {
        const parsed = readHistoryLocation(event.state);
        if (!parsed) return;
        const current: NavLocation = { view, modal };
        if (sameLocation(current, parsed.location)) {
            historyIndex = parsed.index;
            return;
        }
        const activeIndex = historyIndex;
        void confirmLeave(current, parsed.location).then(allow => {
            if (allow) {
                historyIndex = parsed.index;
                applyLocation(parsed.location);
            } else if (activeIndex !== parsed.index) {
                window.history.go(activeIndex - parsed.index);
            }
        });
    }

    function selectView(item: NavItem): void {
        if (!isViewId(item.id)) return;
        if (modal !== null) return;
        const next = item.id;
        if (next === view) {
            scrollMainToTop();
            return;
        }
        const source: NavLocation = { view, modal };
        const target: NavLocation = { view: next, modal: null };
        void confirmLeave(source, target).then(allow => {
            if (allow) pushLocation(target);
        });
    }

</script>

{#if loading}
    <div class="boot-state">
        <div class="boot-state__card">
            <div class="row" style="justify-content: center;">
                <Spinner size={20} label="Loading Steward" />
                <span class="muted">Loading Steward…</span>
            </div>
        </div>
    </div>
{:else if bootError || !info || !snapshot || !config}
    <div class="boot-state">
        <div class="boot-state__card page-stack">
            <Alert tone="danger" title="Steward could not start">
                {bootError || 'The backend did not return the initial state.'}
            </Alert>
            <div class="row">
                <Button variant="primary" onclick={loadBootstrap}>Retry</Button>
            </div>
        </div>
    </div>
{:else}
    <AppLayout
        class={snapshot.self.available ? 'app-layout--update' : ''}
        sidebarWidth="232px"
        padding="md"
        brandIcon="/appicon.svg"
        brandName="Steward"
        brandSubline="mise package manager"
        persistKey="steward:sidebar-collapsed"
        navItems={navItems}
        activeNav={view}
        onnavselect={selectView}
        mobileNavLabel="Workspace"
        bind:theme={theme}
        onsettings={openSettings}
        onthemechange={handleThemeChange}
        windowControls
        {maximized}
        onminimize={minimizeWindow}
        onmaximize={toggleMaximizeWindow}
        onclose={closeWindow}
    >
        {#snippet sidebar()}
            <div class="sidebar-shell">
                <SidebarNav items={navItems} active={view} onselect={selectView} title="Workspace" />
                <div class="sidebar-foot tr-sidebar-footer">
                    <div class="sidebar-foot__row">
                        <span>Version</span>
                        <span class="mono">{formatVersion(info!.version)}</span>
                    </div>
                    <div class="sidebar-foot__row">
                        <span>Build</span>
                        <Badge tone="neutral">
                            {info!.releaseVerified ? 'GitHub release' : 'local build'}
                        </Badge>
                    </div>
                    <div class="sidebar-foot__row">
                        <span>mise</span>
                        {#if info!.miseInstalled}
                            <span class="mono">{formatVersion(info!.miseVersion ?? 'installed')}</span>
                        {:else}
                            <Badge tone="danger">missing</Badge>
                        {/if}
                    </div>
                    <div class="sidebar-foot__row">
                        <span>Portier</span>
                        {#if info!.portierInstalled}
                            <span class="mono">{formatVersion(info!.portierVersion ?? 'installed')}</span>
                        {:else}
                            <Badge tone="neutral">not installed</Badge>
                        {/if}
                    </div>
                </div>
            </div>
        {/snippet}

        <div hidden={view !== 'updates'}>
            <UpdatesView
                appInfo={info}
                {snapshot}
                onSnapshot={handleSnapshot}
                onInfo={next => (info = next)}
                registerOpen={modal === 'register'}
                onOpenRegister={() => openModal('register')}
                onCloseRegister={() => requestCloseModal('register')}
            />
        </div>
        {#if view === 'mise'}
            <MiseConfigView
                onSaved={() => void refreshPackages()}
                reloadConfirmOpen={modal === 'reload-confirm'}
                onOpenReloadConfirm={() => openModal('reload-confirm')}
                onCloseReloadConfirm={() => requestCloseModal('reload-confirm')}
                bind:pageDirty={miseDirty}
            />
        {:else if view === 'portier'}
            <PortierView
                onInfoRefresh={() => void refreshInfo()}
                deleteConfirmOpen={modal === 'delete-confirm'}
                onOpenDeleteConfirm={() => openModal('delete-confirm')}
                onCloseDeleteConfirm={() => requestCloseModal('delete-confirm')}
                bind:pageDirty={portierDirty}
            />
        {/if}
    </AppLayout>
    <SettingsDialog
        open={modal === 'settings'}
        appInfo={info}
        {snapshot}
        {config}
        {theme}
        bind:dirty={settingsDirty}
        onSnapshot={handleSnapshot}
        onConfigSaved={handleConfigSaved}
        onInfoRefresh={refreshInfo}
        onClose={() => requestCloseModal('settings')}
    />
    <ConfirmDialog
        open={discardOpen}
        title="Discard unsaved changes?"
        message={discardMessage}
        confirmLabel="Discard changes"
        cancelLabel="Keep editing"
        tone="danger"
        onConfirm={() => resolveDiscard(true)}
        onClose={() => resolveDiscard(false)}
    />
    <ToastHost />
{/if}
