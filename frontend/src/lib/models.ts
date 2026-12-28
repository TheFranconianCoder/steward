import type {
    AppInfo,
    MiseFile,
    MiseKeyValue,
    MiseSetting,
    MiseTool,
    PackageSnapshot,
    PackageTool,
    PortierApp,
    PortierConfig,
    PortierKeyValue,
    PortierMiseRunner,
    PortierRegisterResult,
    PortierStatus,
    PortierStatusApp,
    StewardConfig,
    UpdateResult,
} from '../../bindings/github.com/TheFranconianCoder/steward/internal/adapters/presenter/wails/models';

export type {
    AppInfo,
    MiseFile,
    MiseKeyValue as KeyValue,
    MiseSetting,
    MiseTool,
    PackageSnapshot,
    PackageTool,
    PortierApp,
    PortierConfig,
    PortierKeyValue,
    PortierMiseRunner,
    PortierRegisterResult,
    PortierStatus,
    PortierStatusApp,
    StewardConfig,
    UpdateResult,
};

/** Editable mise config with the generated nullable slices normalized to arrays. */
export type EditableMiseFile = Omit<
    MiseFile,
    'tools' | 'env' | 'settings' | 'toolAliases'
> & {
    tools: MiseTool[];
    env: MiseKeyValue[];
    settings: MiseSetting[];
    toolAliases: MiseKeyValue[];
};

export function normalizeMiseFile(file: MiseFile): EditableMiseFile {
    return {
        ...file,
        tools: file.tools ?? [],
        env: file.env ?? [],
        settings: file.settings ?? [],
        toolAliases: file.toolAliases ?? [],
    };
}

export function defaultPortierMiseRunner(): PortierMiseRunner {
    return {
        tool: '',
        dir: '',
        bin: '',
        dataDir: '',
        configDir: '',
        globalConfig: '',
        autoInstall: false,
    };
}

/** Editable Portier manifest with generated nullable fields normalized. */
export type EditablePortierApp = Omit<PortierApp, 'mise' | 'args' | 'env'> & {
    mise: PortierMiseRunner;
    args: string[];
    env: PortierKeyValue[];
};

export function normalizePortierApp(app: PortierApp): EditablePortierApp {
    return {
        ...app,
        mise: app.mise ?? defaultPortierMiseRunner(),
        args: app.args ?? [],
        env: app.env ?? [],
    };
}

export type ViewPortierStatus = Omit<PortierStatus, 'apps'> & {
    apps: PortierStatusApp[];
};

export function normalizePortierStatus(status: PortierStatus): ViewPortierStatus {
    return { ...status, apps: status.apps ?? [] };
}
