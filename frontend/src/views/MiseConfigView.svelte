<script lang="ts">
    import { onMount } from 'svelte';

    import {
        Alert,
        Badge,
        Button,
        Card,
        ConfirmDialog,
        EmptyState,
        Icon,
        IconButton,
        Input,
        PageHeader,
        Select,
        Tabs,
        toast,
        type SelectOption,
        type TabItem,
    } from 'tool-roll';

    import { errorText, StewardService } from '../lib/api';
    import { ensureMinimumBusy } from '../lib/timing';
    import {
        normalizeMiseFile,
        type EditableMiseFile,
        type KeyValue,
        type MiseSetting,
        type MiseTool,
    } from '../lib/models';

    interface Props {
        onSaved?: () => void;
        reloadConfirmOpen?: boolean;
        onOpenReloadConfirm?: () => void;
        onCloseReloadConfirm?: () => void;
        pageDirty?: boolean;
    }

    let {
        onSaved,
        reloadConfirmOpen = false,
        onOpenReloadConfirm,
        onCloseReloadConfirm,
        pageDirty = $bindable(false),
    }: Props = $props();

    let files = $state<EditableMiseFile[]>([]);
    let baseline = $state<Record<string, string>>({});
    let activePath = $state('');
    let loading = $state(true);
    let reloading = $state(false);
    let saving = $state(false);
    let error = $state('');

    const active = $derived(files.find(file => file.path === activePath));
    const tabs = $derived<TabItem[]>(
        files.map(file => ({
            id: file.path,
            label: file.name,
            count: file.error ? undefined : file.tools.length,
        }))
    );
    const dirty = $derived(active ? serializeFile(active) !== baseline[active.path] : false);
    const anyDirty = $derived(files.some(file => serializeFile(file) !== baseline[file.path]));
    const editable = $derived(Boolean(active && !active.error));

    $effect(() => {
        pageDirty = anyDirty;
    });

    const settingKinds: SelectOption[] = [
        { value: 'string', label: 'String' },
        { value: 'bool', label: 'Boolean' },
        { value: 'number', label: 'Number' },
        { value: 'array', label: 'Array' },
        { value: 'object', label: 'Object' },
    ];
    const boolOptions: SelectOption[] = [
        { value: 'true', label: 'true' },
        { value: 'false', label: 'false' },
    ];

    onMount(() => {
        void loadFiles();
    });

    function serializeFile(file: EditableMiseFile): string {
        return JSON.stringify({
            tools: file.tools,
            env: file.env,
            settings: file.settings,
            toolAliases: file.toolAliases,
        });
    }

    function storeFiles(next: EditableMiseFile[]): void {
        files = next;
        baseline = Object.fromEntries(next.map(file => [file.path, serializeFile(file)]));
        if (!next.some(file => file.path === activePath)) {
            activePath = next[0]?.path ?? '';
        }
    }

    async function loadFiles(): Promise<void> {
        loading = true;
        error = '';
        try {
            const next = (await StewardService.ListMiseConfigs()) ?? [];
            storeFiles(next.map(normalizeMiseFile));
        } catch (err) {
            error = errorText(err);
        } finally {
            loading = false;
        }
    }

    async function reloadFiles(): Promise<void> {
        if (reloading) return;
        reloading = true;
        error = '';
        const startedAt = performance.now();
        try {
            const next = (await StewardService.ListMiseConfigs()) ?? [];
            storeFiles(next.map(normalizeMiseFile));
        } catch (err) {
            error = errorText(err);
        } finally {
            await ensureMinimumBusy(startedAt);
            reloading = false;
        }
    }

    function reload(): void {
        if (loading || saving || reloading) return;
        if (anyDirty) {
            onOpenReloadConfirm?.();
            return;
        }
        void reloadFiles();
    }

    function confirmReload(): void {
        onCloseReloadConfirm?.();
        void reloadFiles();
    }

    function closeReloadConfirm(): void {
        onCloseReloadConfirm?.();
    }

    async function save(): Promise<void> {
        if (!active || saving) return;
        saving = true;
        error = '';
        const startedAt = performance.now();
        try {
            const payload = $state.snapshot(active) as EditableMiseFile;
            const saved = normalizeMiseFile(await StewardService.SaveMiseConfig(payload));
            files = files.map(file => (file.path === saved.path ? saved : file));
            baseline = { ...baseline, [saved.path]: serializeFile(saved) };
            toast(`${saved.name} saved`, 'success');
            onSaved?.();
        } catch (err) {
            error = errorText(err);
            toast('Could not save mise config', 'danger');
        } finally {
            await ensureMinimumBusy(startedAt);
            saving = false;
        }
    }

    function addTool(): void {
        if (!active) return;
        const tool: MiseTool = { name: '', version: 'latest', assetPattern: '' };
        active.tools = [...active.tools, tool];
    }

    function removeTool(index: number): void {
        if (!active) return;
        active.tools = active.tools.filter((_, i) => i !== index);
    }

    function addKeyValue(section: 'env' | 'toolAliases'): void {
        if (!active) return;
        const item: KeyValue = { key: '', value: '' };
        active[section] = [...active[section], item];
    }

    function removeKeyValue(section: 'env' | 'toolAliases', index: number): void {
        if (!active) return;
        active[section] = active[section].filter((_, i) => i !== index);
    }

    function addSetting(): void {
        if (!active) return;
        const setting: MiseSetting = { key: '', value: '', kind: 'string' };
        active.settings = [...active.settings, setting];
    }

    function removeSetting(index: number): void {
        if (!active) return;
        active.settings = active.settings.filter((_, i) => i !== index);
    }

    function settingLocked(setting: MiseSetting): boolean {
        return Boolean(setting.complex) && setting.kind !== 'array' && setting.kind !== 'object';
    }

    function changeKind(setting: MiseSetting, kind: string): void {
        setting.kind = kind;
        setting.complex = false;
        if (kind === 'bool' && setting.value !== 'true' && setting.value !== 'false') {
            setting.value = 'false';
        } else if (kind === 'number' && (setting.value === '' || Number.isNaN(Number(setting.value)))) {
            setting.value = '0';
        } else if (kind === 'array' && !setting.value.trim().startsWith('[')) {
            setting.value = '[]';
        } else if (kind === 'object' && !setting.value.trim().startsWith('{')) {
            setting.value = '{}';
        }
    }
</script>

<div class="page">
    <PageHeader
        eyebrow="Local configuration"
        title="mise Config"
        description="Structured editor for ~/.config/mise/config.toml and conf.d fragments. Project-level configs are never loaded or modified."
    >
        {#snippet actions()}
            <Button variant="secondary" loading={reloading} onclick={reload} disabled={loading || saving || reloading}>
                <Icon name="refresh" size={14} />
                Reload
            </Button>
            <Button variant="primary" loading={saving} disabled={!dirty || !editable || reloading} onclick={save}>
                <Icon name="check" size={14} />
                Save file
            </Button>
        {/snippet}
    </PageHeader>

    {#if error}
        <Alert tone="danger" title="mise configuration error">
            {error}
        </Alert>
    {:else if loading}
        <Card>
            <p class="empty-line">Loading local mise configs…</p>
        </Card>
    {:else if !active}
        <EmptyState icon="file" title="No local mise config found" text="config.toml could not be loaded." />
    {:else}
        <div class="page-stack">
            <Card padding="none">
                <div style="padding: 10px 14px 0;">
                    <Tabs items={tabs} bind:value={activePath} ariaLabel="mise configuration files" />
                </div>
                <div style="padding: 12px 14px; display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
                    <span class="path-line mono">{active.path}</span>
                    {#if active.error}
                        <Badge tone="danger">parse error</Badge>
                    {:else if !active.exists}
                        <Badge tone="warning">not created yet</Badge>
                    {:else if dirty}
                        <Badge tone="accent">unsaved changes</Badge>
                    {:else}
                        <Badge tone="neutral">local config</Badge>
                    {/if}
                </div>
            </Card>

            {#if active.error}
                <Alert tone="danger" title="This TOML file could not be parsed">
                    {active.error}
                </Alert>
            {:else}
                {#if !active.exists}
                    <Alert tone="info" title="This file does not exist yet">
                        Saving creates <code>{active.path}</code> with only the sections you add below.
                    </Alert>
                {/if}

                <Card
                    title="Tools"
                    description="Version requests for your global tool set. Adding an asset pattern writes the object form with asset_pattern."
                >
                    {#snippet actions()}
                        <Button size="sm" variant="secondary" onclick={addTool}>
                            <Icon name="plus" size={13} />
                            Add tool
                        </Button>
                    {/snippet}
                    {#if active.tools.length === 0}
                        <p class="empty-line">No tools defined in this file.</p>
                    {:else}
                        <div class="stack">
                            <div class="tool-form-row tool-form-row__head">
                                <span>Tool</span>
                                <span>Version</span>
                                <span>Asset pattern (optional)</span>
                                <span></span>
                            </div>
                            {#each active.tools as tool, index (index)}
                                <div class="tool-form-row">
                                    <Input
                                        placeholder="e.g. node"
                                        mono
                                        bind:value={tool.name}
                                        disabled={saving}
                                    />
                                    <Input
                                        placeholder="e.g. 24 or latest"
                                        mono
                                        bind:value={tool.version}
                                        disabled={saving}
                                    />
                                    <Input
                                        placeholder="asset_pattern"
                                        mono
                                        bind:value={tool.assetPattern}
                                        disabled={saving}
                                    />
                                    <IconButton
                                        icon="trash"
                                        label={`Remove tool ${tool.name || index + 1}`}
                                        variant="ghost"
                                        size="sm"
                                        disabled={saving}
                                        onclick={() => removeTool(index)}
                                    />
                                </div>
                            {/each}
                            <div class="callout">
                                A non-empty <code>asset_pattern</code> writes
                                <code>tool = &#123; version = "…", asset_pattern = "…" &#125;</code>. Extra options already
                                present in an object entry are preserved.
                            </div>
                        </div>
                    {/if}
                </Card>

                <Card title="Environment" description="[env] variables applied by mise. Complex directives (e.g. _.file) are preserved read-only.">
                    {#snippet actions()}
                        <Button size="sm" variant="secondary" onclick={() => addKeyValue('env')}>
                            <Icon name="plus" size={13} />
                            Add variable
                        </Button>
                    {/snippet}
                    {#if active.env.length === 0}
                        <p class="empty-line">No environment variables in this file.</p>
                    {:else}
                        <div class="kv-list">
                            <div class="kv-row tool-form-row__head">
                                <span>Key</span>
                                <span>Value</span>
                                <span></span>
                            </div>
                            {#each active.env as item, index (index)}
                                <div class="kv-row">
                                    <Input
                                        id={`env-key-${index}`}
                                        placeholder="KEY"
                                        mono
                                        bind:value={item.key}
                                        readonly={item.complex}
                                        disabled={saving}
                                    />
                                    <Input
                                        id={`env-value-${index}`}
                                        placeholder="value"
                                        mono
                                        bind:value={item.value}
                                        readonly={item.complex}
                                        disabled={saving}
                                    />
                                    <IconButton
                                        icon="trash"
                                        label={`Remove environment variable ${item.key || index + 1}`}
                                        size="sm"
                                        disabled={saving}
                                        onclick={() => removeKeyValue('env', index)}
                                    />
                                </div>
                            {/each}
                        </div>
                    {/if}
                </Card>

                <Card
                    title="Settings"
                    description="[settings] values with explicit types. Arrays use [item, ...] and objects use &#123; key = value &#125; inline TOML syntax."
                >
                    {#snippet actions()}
                        <Button size="sm" variant="secondary" onclick={addSetting}>
                            <Icon name="plus" size={13} />
                            Add setting
                        </Button>
                    {/snippet}
                    {#if active.settings.length === 0}
                        <p class="empty-line">No mise settings in this file.</p>
                    {:else}
                        <div class="kv-list">
                            <div class="kv-row kv-row--settings tool-form-row__head">
                                <span>Key</span>
                                <span>Type</span>
                                <span>Value</span>
                                <span></span>
                            </div>
                            {#each active.settings as setting, index (index)}
                                <div class="kv-row kv-row--settings">
                                    <Input
                                        id={`setting-key-${index}`}
                                        placeholder="setting"
                                        mono
                                        bind:value={setting.key}
                                        readonly={settingLocked(setting)}
                                        disabled={saving}
                                    />
                                    <Select
                                        id={`setting-kind-${index}`}
                                        value={setting.kind}
                                        options={settingKinds}
                                        onchange={value => changeKind(setting, value)}
                                        disabled={saving || settingLocked(setting)}
                                    />
                                    {#if setting.kind === 'bool' && !settingLocked(setting)}
                                        <Select
                                            id={`setting-value-${index}`}
                                            value={setting.value}
                                            options={boolOptions}
                                            onchange={value => (setting.value = value)}
                                            disabled={saving}
                                        />
                                    {:else}
                                        <Input
                                            id={`setting-value-${index}`}
                                            type={setting.kind === 'number' && !settingLocked(setting) ? 'number' : 'text'}
                                            placeholder={setting.kind === 'array'
                                                ? '["a", "b"]'
                                                : setting.kind === 'object'
                                                  ? '{ key = "value" }'
                                                  : 'value'}
                                            mono
                                            bind:value={setting.value}
                                            readonly={settingLocked(setting)}
                                            disabled={saving}
                                        />
                                    {/if}
                                    <IconButton
                                        icon="trash"
                                        label={`Remove setting ${setting.key || index + 1}`}
                                        size="sm"
                                        disabled={saving}
                                        onclick={() => removeSetting(index)}
                                    />
                                </div>
                            {/each}
                        </div>
                    {/if}
                </Card>

                <Card title="Tool aliases" description="[tool_alias] names that map to another backend tool">
                    {#snippet actions()}
                        <Button size="sm" variant="secondary" onclick={() => addKeyValue('toolAliases')}>
                            <Icon name="plus" size={13} />
                            Add alias
                        </Button>
                    {/snippet}
                    {#if active.toolAliases.length === 0}
                        <p class="empty-line">No tool aliases in this file.</p>
                    {:else}
                        <div class="kv-list">
                            <div class="kv-row tool-form-row__head">
                                <span>Alias</span>
                                <span>Target</span>
                                <span></span>
                            </div>
                            {#each active.toolAliases as item, index (index)}
                                <div class="kv-row">
                                    <Input
                                        id={`alias-key-${index}`}
                                        placeholder="alias"
                                        mono
                                        bind:value={item.key}
                                        disabled={saving}
                                    />
                                    <Input
                                        id={`alias-value-${index}`}
                                        placeholder="go:github.com/…"
                                        mono
                                        bind:value={item.value}
                                        disabled={saving}
                                    />
                                    <IconButton
                                        icon="trash"
                                        label={`Remove tool alias ${item.key || index + 1}`}
                                        size="sm"
                                        disabled={saving}
                                        onclick={() => removeKeyValue('toolAliases', index)}
                                    />
                                </div>
                            {/each}
                        </div>
                    {/if}
                </Card>
            {/if}
        </div>
    {/if}
</div>

<ConfirmDialog
    open={reloadConfirmOpen}
    title="Discard unsaved changes?"
    message="Reloading replaces every unsaved change in your local mise config files with the saved versions."
    confirmLabel="Discard and reload"
    cancelLabel="Keep editing"
    tone="danger"
    onConfirm={confirmReload}
    onClose={closeReloadConfirm}
/>
