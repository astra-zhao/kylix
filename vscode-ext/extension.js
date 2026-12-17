const vscode = require('vscode');
const path = require('path');

let client;
let statusBarItem;

/**
 * Resolve the Kylix compiler path.
 *
 * Order of precedence:
 *  1. kylix.compiler.path setting (if set and non-empty)
 *  2. KYLIX_PATH environment variable
 *  3. "kylix" (assumed on PATH)
 */
function resolveCompilerPath(config) {
    const fromConfig = config.get('compiler.path', '');
    if (fromConfig && fromConfig.trim() !== '') {
        return fromConfig.trim();
    }
    if (process.env.KYLIX_PATH) {
        return process.env.KYLIX_PATH;
    }
    return 'kylix';
}

/**
 * Build the LSP server executable descriptor.
 */
function serverOptions(compilerPath) {
    const exec = {
        command: compilerPath,
        args: ['lsp'],
        options: { cwd: vscode.workspace.rootPath || process.cwd() }
    };
    return {
        run: exec,
        debug: exec
    };
}

function activate(context) {
    const config = vscode.workspace.getConfiguration('kylix');

    // Keep terminal commands available when the language server is disabled.
    for (const [command, label, action] of [
        ['kylix.compile', 'Compile', 'build'],
        ['kylix.run', 'Run', 'run'],
        ['kylix.debugAtCursor', 'Debug', 'debug']
    ]) {
        context.subscriptions.push(vscode.commands.registerCommand(command, async () => {
            const editor = vscode.window.activeTextEditor;
            if (!editor || editor.document.languageId !== 'kylix' || editor.document.uri.scheme !== 'file') {
                return vscode.window.showWarningMessage('Open a saved .klx file first.');
            }
            const doc = editor.document;
            if (doc.isDirty && !(await doc.save())) return;
            const args = [action];
            if (action === 'debug') args.push('--break', String(editor.selection.active.line + 1));
            args.push(doc.fileName);
            const terminal = vscode.window.createTerminal({
                name: 'Kylix ' + label,
                cwd: vscode.workspace.getWorkspaceFolder(doc.uri)?.uri.fsPath || path.dirname(doc.fileName),
                shellPath: resolveCompilerPath(vscode.workspace.getConfiguration('kylix', doc.uri)),
                shellArgs: args
            });
            terminal.show(action !== 'debug');
        }));
    }

    if (!config.get('lsp.enabled', true)) {
        console.log('Kylix LSP is disabled');
        return;
    }

    const { LanguageClient } = require('vscode-languageclient/node');
    const compilerPath = resolveCompilerPath(config);

    // Status bar indicator showing LSP connection state.
    statusBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Right, 50);
    statusBarItem.text = '$(symbol-keyword) Kylix';
    statusBarItem.tooltip = 'Kylix Language Server: starting…';
    statusBarItem.show();
    context.subscriptions.push(statusBarItem);

    // Create language client (the client manages the server process lifecycle —
    // do NOT spawn the process manually, or two servers will start).
    client = new LanguageClient(
        'kylix',
        'Kylix Language Server',
        serverOptions(compilerPath),
        {
            documentSelector: [{ scheme: 'file', language: 'kylix' }],
            synchronize: {
                fileEvents: vscode.workspace.createFileSystemWatcher('**/*.klx')
            }
        }
    );

    client.start().then(() => {
        statusBarItem.tooltip = `Kylix Language Server: ready (${compilerPath})`;
    }).catch((err) => {
        statusBarItem.text = '$(error) Kylix';
        statusBarItem.tooltip = `Kylix LSP failed to start: ${err.message}`;
        vscode.window.showErrorMessage(
            `Failed to start Kylix Language Server via "${compilerPath}". ` +
            `Set "kylix.compiler.path" or KYLIX_PATH. (${err.message})`
        );
    });

    console.log('Kylix extension activated');
}

function deactivate() {
    if (client) {
        return client.stop();
    }
}

module.exports = {
    activate,
    deactivate
};
