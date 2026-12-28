<script lang="ts">
    import {
        Button,
        Card,
        FormField,
        Icon,
        IconButton,
        Input,
        Select,
        Switch,
        type SelectOption,
    } from 'tool-roll';

    import type { EditablePortierApp } from '../lib/models';

    interface Props {
        app: EditablePortierApp;
        isNew?: boolean;
        dirty?: boolean;
        saving?: boolean;
        onSave: () => void;
        onDelete?: () => void;
        onCancel?: () => void;
    }

    let { app, isNew = false, dirty = true, saving = false, onSave, onDelete, onCancel }: Props = $props();

    const runnerOptions: SelectOption[] = [
        { value: 'command', label: 'Command' },
        { value: 'mise', label: 'mise tool' },
    ];
    const modeOptions: SelectOption[] = [
        { value: 'lazy', label: 'lazy — start on demand' },
        { value: 'eager', label: 'eager — start at login' },
    ];
    const transportOptions: SelectOption[] = [
        { value: 'auto', label: 'auto' },
        { value: 'unix', label: 'unix' },
        { value: 'tcp', label: 'tcp' },
    ];

    function ensureMise(): void {
        if (!app.mise.tool) app.mise.tool = app.name;
    }

    function changeRunner(value: string): void {
        app.runner = value;
        if (value === 'mise') ensureMise();
    }

    function addArg(): void {
        app.args = [...app.args, ''];
    }

    function removeArg(index: number): void {
        app.args = app.args.filter((_, i) => i !== index);
    }

    function addEnv(): void {
        app.env = [...app.env, { key: '', value: '' }];
    }

    function removeEnv(index: number): void {
        app.env = app.env.filter((_, i) => i !== index);
    }

    $effect(() => {
        if (app.runner === 'mise') ensureMise();
    });
</script>

<div class="page-stack">
    <Card
        title={isNew ? 'New app manifest' : `Manifest: ${app.name || 'unnamed'}`}
        description="Stored as a YAML file in the Portier apps directory."
    >
        {#snippet actions()}
            <div class="card-actions">
                {#if onCancel}
                    <Button variant="ghost" size="sm" onclick={onCancel} disabled={saving}>Cancel</Button>
                {/if}
                {#if onDelete}
                    <Button variant="danger" size="sm" onclick={onDelete} disabled={saving}>
                        <Icon name="trash" size={13} />
                        Delete
                    </Button>
                {/if}
                <Button variant="primary" size="sm" loading={saving} disabled={saving || !dirty} onclick={onSave}>
                    <Icon name="check" size={13} />
                    Save app
                </Button>
            </div>
        {/snippet}

        <div class="form-grid">
            <FormField label="Name" forId="portier-app-name" hint={isNew ? 'Lowercase, digits and hyphens' : 'Existing manifest file'}>
                <Input
                    id="portier-app-name"
                    mono
                    readonly={!isNew}
                    bind:value={app.name}
                    placeholder="e.g. roughcast"
                    disabled={saving}
                />
            </FormField>
            <FormField label="Runner" forId="portier-app-runner">
                <Select
                    id="portier-app-runner"
                    value={app.runner}
                    options={runnerOptions}
                    onchange={changeRunner}
                    disabled={saving}
                />
            </FormField>
            <FormField label="Mode" forId="portier-app-mode">
                <Select
                    id="portier-app-mode"
                    value={app.mode}
                    options={modeOptions}
                    onchange={value => (app.mode = value)}
                    disabled={saving}
                />
            </FormField>
            <FormField label="Transport" forId="portier-app-transport">
                <Select
                    id="portier-app-transport"
                    value={app.transport}
                    options={transportOptions}
                    onchange={value => (app.transport = value)}
                    disabled={saving}
                />
            </FormField>
        </div>

        <div class="subtle-divider" style="margin: 14px 0;"></div>

        {#if app.runner === 'command'}
            <FormField label="Command" forId="portier-app-command" hint="Absolute path to the executable">
                <Input
                    id="portier-app-command"
                    mono
                    bind:value={app.command}
                    placeholder="/usr/local/bin/my-app"
                    disabled={saving}
                />
            </FormField>
        {:else}
            <div class="form-grid">
                <FormField label="mise tool" forId="portier-app-mise-tool" hint="Tool name resolved by mise exec">
                    <Input id="portier-app-mise-tool" mono bind:value={app.mise.tool} disabled={saving} />
                </FormField>
                <FormField label="Project dir" forId="portier-app-mise-dir" hint="Optional -C directory for mise">
                    <Input id="portier-app-mise-dir" mono bind:value={app.mise.dir} placeholder="/home/me/Code/app" disabled={saving} />
                </FormField>
                <FormField label="mise binary" forId="portier-app-mise-bin" hint="Optional absolute path">
                    <Input id="portier-app-mise-bin" mono bind:value={app.mise.bin} disabled={saving} />
                </FormField>
                <FormField label="Data dir" forId="portier-app-mise-data">
                    <Input id="portier-app-mise-data" mono bind:value={app.mise.dataDir} disabled={saving} />
                </FormField>
                <FormField label="Config dir" forId="portier-app-mise-config">
                    <Input id="portier-app-mise-config" mono bind:value={app.mise.configDir} disabled={saving} />
                </FormField>
                <FormField label="Global config" forId="portier-app-mise-global">
                    <Input id="portier-app-mise-global" mono bind:value={app.mise.globalConfig} disabled={saving} />
                </FormField>
                <div class="span-all">
                    <Switch
                        bind:checked={app.mise.autoInstall}
                        label="Allow mise auto-install"
                        description="Lets mise download a missing tool when Portier starts the app. Off sets MISE_NOT_FOUND_AUTO_INSTALL=0 and reports the missing tool instead."
                    />
                </div>
            </div>
        {/if}

        <div class="subtle-divider" style="margin: 14px 0;"></div>

        <div class="form-grid">
            <FormField label="Cwd" forId="portier-app-cwd" hint="Optional absolute working directory">
                <Input id="portier-app-cwd" mono bind:value={app.cwd} disabled={saving} />
            </FormField>
            <FormField label="Origin" forId="portier-app-origin" hint="Blank uses the daemon's default origin">
                <Input id="portier-app-origin" mono bind:value={app.origin} placeholder="127.0.0.231:0" disabled={saving} />
            </FormField>
            <FormField label="Health path" forId="portier-app-health">
                <Input id="portier-app-health" mono bind:value={app.health} disabled={saving} />
            </FormField>
            <FormField label="Quit path" forId="portier-app-quit">
                <Input id="portier-app-quit" mono bind:value={app.quit} disabled={saving} />
            </FormField>
            <FormField label="Open path" forId="portier-app-open">
                <Input id="portier-app-open" mono bind:value={app.openPath} disabled={saving} />
            </FormField>
            <FormField label="Minimum Portier" forId="portier-app-min">
                <Input id="portier-app-min" mono bind:value={app.minPortier} placeholder="optional" disabled={saving} />
            </FormField>
        </div>
    </Card>

    <Card title="Arguments" description="Passed to the app after the Portier transport flags">
        {#snippet actions()}
            <Button size="sm" variant="secondary" onclick={addArg} disabled={saving}>
                <Icon name="plus" size={13} />
                Add argument
            </Button>
        {/snippet}
        {#if app.args.length === 0}
            <p class="empty-line">No arguments.</p>
        {:else}
            <div class="kv-list">
                {#each app.args as arg, index (index)}
                    <div class="kv-row kv-row--args">
                        <Input
                            mono
                            value={arg}
                            placeholder={`argument ${index + 1}`}
                            oninput={value => (app.args[index] = value)}
                            disabled={saving}
                        />
                        <IconButton
                            icon="trash"
                            label={`Remove argument ${index + 1}`}
                            size="sm"
                            disabled={saving}
                            onclick={() => removeArg(index)}
                        />
                    </div>
                {/each}
            </div>
        {/if}
    </Card>

    <Card title="Environment" description="Extra environment variables for the launched process">
        {#snippet actions()}
            <Button size="sm" variant="secondary" onclick={addEnv} disabled={saving}>
                <Icon name="plus" size={13} />
                Add variable
            </Button>
        {/snippet}
        {#if app.env.length === 0}
            <p class="empty-line">No environment overrides.</p>
        {:else}
            <div class="kv-list">
                {#each app.env as item, index (index)}
                    <div class="kv-row">
                        <Input
                            mono
                            value={item.key}
                            placeholder="KEY"
                            oninput={value => (item.key = value)}
                            disabled={saving}
                        />
                        <Input
                            mono
                            value={item.value}
                            placeholder="value"
                            oninput={value => (item.value = value)}
                            disabled={saving}
                        />
                        <IconButton
                            icon="trash"
                            label={`Remove environment variable ${index + 1}`}
                            size="sm"
                            disabled={saving}
                            onclick={() => removeEnv(index)}
                        />
                    </div>
                {/each}
            </div>
        {/if}
    </Card>
</div>
