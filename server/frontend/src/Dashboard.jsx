import React, { useEffect, useRef, useState } from 'react';
import { Logo } from './Logo.jsx';
import { CampaignProvider, useCampaign } from './CampaignContext.jsx';
import { AgentSocketProvider, useAgentSocket } from './AgentSocketContext.jsx';
import { FilesView } from './FilesView.jsx';
import { BuilderView } from './BuilderView.jsx';
import { split } from 'shlex';
import { authFetch } from './authFetch.js';
import { hasFlag } from 'country-flag-icons';

const maxCampaignPaths = 5;

const regionNames = (() => {
  try {
    return new Intl.DisplayNames(undefined, { type: 'region' });
  } catch {
    return null;
  }
})();

function countryLabel(code) {
  if (!code) return '—';
  try {
    return regionNames?.of(code) ?? code;
  } catch {
    return code;
  }
}

function cleanText(value) {
  return typeof value === 'string' ? value.replace(/\0/g, '') : '';
}

function cleanClient(client) {
  return {
    ...client,
    name: cleanText(client.name),
    username: cleanText(client.username),
    hostname: cleanText(client.hostname),
    domain: cleanText(client.domain),
    country: cleanText(client.country),
  };
}

function CountryCell({ code }) {
  const country = cleanText(code).trim().toUpperCase();
  if (!country) return <span>—</span>;
  const label = countryLabel(country);
  if (!hasFlag(country)) return <span>{label}</span>;
  return <span className="country-cell" title={label}>
    <span className={`flag:${country} country-flag`} aria-hidden="true" />
    <span>{label}</span>
  </span>;
}

function CampaignPicker() {
  const { campaigns, currentCampaignId, selectCampaign, status, retry } = useCampaign();
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState('');
  const [paths, setPaths] = useState(['']);
  const [saving, setSaving] = useState(false);
  const [createError, setCreateError] = useState('');
  const placeholder = status === 'loading' ? 'Loading campaigns…' : status === 'error' ? 'Campaigns unavailable' : campaigns.length ? 'Select a campaign' : 'No campaigns';

  async function createCampaign(event) {
    event.preventDefault();
    const value = name.trim();
    const campaignPaths = paths.map(path => path.trim());
    if (!value || campaignPaths.some(path => !path.startsWith('/')) || saving) return;
    setSaving(true);
    setCreateError('');
    try {
      const response = await authFetch('/rest/campaigns/new', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: value, paths: campaignPaths }),
        signal: AbortSignal.timeout(15000),
      });
      if (!response.ok) throw new Error('Could not create campaign. Please try again.');
      setName('');
      setPaths(['']);
      setCreating(false);
      retry();
    } catch {
      setCreateError('Could not create campaign. Please try again.');
    } finally {
      setSaving(false);
    }
  }

  return <div className="campaign-picker">
    <label htmlFor="campaign">Campaign</label>
    <select id="campaign" value={currentCampaignId} onChange={event => selectCampaign(event.target.value)} disabled={status === 'loading'}>
      <option value="" disabled={campaigns.length > 0}>{placeholder}</option>
      {campaigns.map(campaign => <option key={campaign.id} value={campaign.id}>{campaign.name}</option>)}
    </select>
    {status === 'ready' && <button className="campaign-create" type="button" aria-expanded={creating} aria-controls="campaign-create-form" onClick={() => { setCreating(value => !value); setCreateError(''); }}>New</button>}
    {creating && status === 'ready' && <form className="campaign-create-form" id="campaign-create-form" onSubmit={createCampaign}>
      <label htmlFor="campaign-name">New campaign</label>
      <input id="campaign-name" value={name} onChange={event => setName(event.target.value)} maxLength={120} autoFocus placeholder="Campaign name" required />
      <div className="campaign-path-heading">
        <span>Paths</span>
        <div className="campaign-path-actions">
          <button type="button" aria-label="Remove last path" title="Remove last path" disabled={paths.length === 1} onClick={() => setPaths(current => current.slice(0, -1))}>−</button>
          <button type="button" aria-label="Add path" title="Add path" disabled={paths.length === maxCampaignPaths} onClick={() => setPaths(current => current.length < maxCampaignPaths ? [...current, ''] : current)}>+</button>
        </div>
      </div>
      <div className="campaign-path-list">{paths.map((path, index) => <input key={index} aria-label={`Path ${index + 1}`} value={path} onChange={event => setPaths(current => current.map((entry, i) => i === index ? event.target.value : entry))} placeholder="/whatever" pattern="/.*" title="Enter a path starting with /" required />)}</div>
      {createError && <p role="alert">{createError}</p>}
      <div className="campaign-form-actions"><button type="button" onClick={() => setCreating(false)}>Cancel</button><button type="submit" disabled={saving || !name.trim() || paths.some(path => !path.trim().startsWith('/'))}>{saving ? 'Creating…' : 'Create'}</button></div>
    </form>}
    {status === 'error' && <div className="campaign-error" role="status">Could not load campaigns. <button onClick={retry}>Retry</button></div>}
  </div>;
}

function UsersPanel({ onSelectClient, selectedClientId }) {
  const { currentCampaignId, status: campaignStatus } = useCampaign();
  const { lastAgent } = useAgentSocket();
  const [clients, setClients] = useState([]);
  const [status, setStatus] = useState('idle');
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [requestedCampaignId, setRequestedCampaignId] = useState('');
  const [attempt, setAttempt] = useState(0);
  const handledAgentRef = useRef(null);

  useEffect(() => {
    if (!currentCampaignId) return;
    const controller = new AbortController();
    setClients([]);
    setRequestedCampaignId(currentCampaignId);
    setStatus('loading');
    async function load() {
      try {
        const response = await authFetch(`/rest/clients/list/${encodeURIComponent(currentCampaignId)}`, {
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
        });
        if (!response.ok) throw new Error('Client request failed');
        const data = await response.json();
        if (!data || (data.clients !== null && !Array.isArray(data.clients))) throw new Error('Invalid client list');
        if (!controller.signal.aborted) {
          setClients((data.clients ?? []).map(cleanClient));
          setStatus('ready');
        }
      } catch {
        if (!controller.signal.aborted) setStatus('error');
      }
    }
    load();
    return () => controller.abort();
  }, [currentCampaignId, attempt]);

  useEffect(() => {
    if (!lastAgent || lastAgent.messageId === handledAgentRef.current) return;
    handledAgentRef.current = lastAgent.messageId;
    if (lastAgent.campaign_id === currentCampaignId) setAttempt(n => n + 1);
  }, [lastAgent, currentCampaignId]);

  const displayStatus = currentCampaignId ? requestedCampaignId === currentCampaignId ? status : 'loading' : campaignStatus === 'loading' ? 'loading' : 'idle';
  return <section className="dashboard-panel users-panel" aria-labelledby="users-title">
    <div className="panel-heading">
      <div><h1 id="users-title">Users</h1></div>
      {displayStatus === 'ready' && <span className="panel-count">{clients.length} {clients.length === 1 ? 'client' : 'clients'}</span>}
    </div>
    <div className="users-body">
      {displayStatus === 'idle' && <p className="panel-empty">choose campaign in top right</p>}
      {displayStatus === 'loading' && <p className="panel-empty">Loading clients…</p>}
      {displayStatus === 'error' && <p className="panel-empty">Could not load clients. <button className="text-action" type="button" onClick={() => setAttempt(n => n + 1)}>Retry</button></p>}
      {displayStatus === 'ready' && clients.length === 0 && <p className="panel-empty">No clients in this campaign yet.</p>}
      {displayStatus === 'ready' && clients.length > 0 && <div className="users-table-wrap"><table className="users-table">
        <thead><tr><th>Codename</th><th>Username</th><th>Hostname</th><th>Domain</th><th>IsAdmin</th><th>Country</th><th><span className="sr-only">Actions</span></th></tr></thead>
        <tbody>{clients.map((client, index) => <tr key={`${client.client_id}-${index}`} className="user-row" data-selected={client.client_id === selectedClientId} tabIndex={0} title="Double-click to open command panel" onDoubleClick={() => onSelectClient(client)} onKeyDown={event => { if (event.key === 'Enter') onSelectClient(client); }}>
          <td className="user-name">{client.name || '—'}</td>
          <td>{client.username || '—'}</td>
          <td className="mono">{client.hostname || '—'}</td>
          <td>{client.domain || '—'}</td>
          <td className={`admin-cell${client.is_admin ? ' is-admin' : ''}`} aria-label={client.is_admin ? 'Administrator' : 'Not administrator'}>{client.is_admin ? '✓' : '✕'}</td>
          <td><CountryCell code={client.country} /></td>
          <td className="user-actions"><button className="client-delete" type="button" aria-label={`Delete client ${client.name || client.client_id}`} title="Delete client" onClick={event => { event.stopPropagation(); setDeleteTarget({ client, campaignId: currentCampaignId }); }} onDoubleClick={event => event.stopPropagation()} onKeyDown={event => event.stopPropagation()}><svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M4 7h16m-10 0V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2M6 7l1 12a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-12M10 11v6m4-6v6" /></svg></button></td>
        </tr>)}</tbody>
      </table></div>}
    </div>
    {deleteTarget && <DeleteClientDialog client={deleteTarget.client} campaignId={deleteTarget.campaignId} onClose={() => setDeleteTarget(null)} onDeleted={() => { setDeleteTarget(null); setAttempt(n => n + 1); }} />}
  </section>;
}

function DeleteClientDialog({ client, campaignId, onClose, onDeleted }) {
  const dialogRef = useRef(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    const dialog = dialogRef.current;
    dialog.showModal();
    return () => { if (dialog.open) dialog.close(); };
  }, []);

  async function exit(method) {
    if (busy) return;
    setBusy(true);
    setError('');
    try {
      const response = await authFetch('/rest/clients/delete', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ client_id: client.client_id, campaign_id: campaignId, exit_method: method }),
        signal: AbortSignal.timeout(15000),
      });
      if (!response.ok) throw new Error('Could not delete client. Please try again.');
      onDeleted();
    } catch (cause) {
      setError(cause instanceof Error && cause.message.startsWith('Could not') ? cause.message : 'Could not delete client. Please try again.');
      setBusy(false);
    }
  }

  return <dialog ref={dialogRef} className="campaign-delete-dialog" aria-labelledby="delete-client-title" aria-describedby="delete-client-warning" onCancel={event => { if (busy) event.preventDefault(); else onClose(); }}>
    <h2 id="delete-client-title">Delete Client</h2>
    <p id="delete-client-warning">Choose Exit method for {client.name || client.hostname || `client ${client.client_id}`}.</p>
    {error && <p className="delete-error" role="alert">{error}</p>}
    <div className="dialog-actions">
      <button type="button" autoFocus disabled={busy} onClick={onClose}>Cancel</button>
      <button className="delete-confirm" type="button" disabled={busy} onClick={() => exit('process')}>{busy ? 'Deleting…' : 'Process'}</button>
      <button className="delete-confirm" type="button" disabled={busy} onClick={() => exit('thread')}>{busy ? 'Deleting…' : 'Thread'}</button>
    </div>
  </dialog>;
}

function newEntryId() {
  if (crypto.randomUUID) return crypto.randomUUID();
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('');
}

function formatAgentOutput(output) {
  const size = Number.isFinite(output.total_size) ? output.total_size : 0;
  const lines = [`[+] Agent called back, sent ${size} bytes`, ''];
  for (const entry of output.outputs ?? []) {
    lines.push(`[*] Output from task ${entry?.task_id ?? 'unknown'}`);
    if (typeof entry?.output_string === 'string') lines.push(entry.output_string);
    lines.push('');
  }
  return lines.join('\n').trimEnd();
}

function formatClientInfo(info) {
  const text = value => value == null || value === '' ? '—' : String(value);
  const admin = info?.is_admin === true || info?.is_admin === 1;
  return [
    `Codename: ${text(info?.client_name)}`,
    `Username: ${text(info?.username)}`,
    `Hostname: ${text(info?.hostname)}`,
    `Domain:   ${text(info?.domain)}`,
    `Country:  ${text(info?.country)}`,
    `Arch:     ${text(info?.arch)}`,
    `PID:      ${text(info?.pid)}`,
    `PPID:     ${text(info?.ppid)}`,
    `Admin:    ${admin ? 'yes' : 'no'}`,
  ].join('\n');
}

function ShellPanel({ shell, onClose }) {
  const { currentCampaignId } = useCampaign();
  const { outputsByAgent } = useAgentSocket();
  const client = shell.client;
  const agentId = shell.agentId;
  const [command, setCommand] = useState('');
  const [entries, setEntries] = useState([]);
  const outputRef = useRef(null);
  const taskRequestsRef = useRef(new Set());
  const seenOutputsRef = useRef(null);

  useEffect(() => () => {
    for (const request of taskRequestsRef.current) request.abort();
    taskRequestsRef.current.clear();
  }, []);

  useEffect(() => {
    const outputs = outputsByAgent[agentId] ?? [];
    if (seenOutputsRef.current === null) {
      seenOutputsRef.current = new Set(outputs.map(output => output.messageId));
      return;
    }
    const unseen = outputs.filter(output => !seenOutputsRef.current.has(output.messageId));
    if (unseen.length === 0) return;
    for (const output of unseen) seenOutputsRef.current.add(output.messageId);
    setEntries(previous => [...previous, ...unseen.map(output => ({
      id: output.messageId || newEntryId(),
      command: null,
      response: formatAgentOutput(output),
    }))]);
  }, [outputsByAgent, agentId]);

  useEffect(() => {
    if (outputRef.current) outputRef.current.scrollTop = outputRef.current.scrollHeight;
  }, [entries]);
  async function submit(event) {
    event.preventDefault();
    const value = command.trim();
    if (!value) return;
    const entryId = newEntryId();
    let tokens;
    try {
      tokens = split(value);
    } catch (error) {
      setEntries(previous => [...previous, { id: entryId, command: value, response: error instanceof Error ? error.message : 'Invalid command.' }]);
      return;
    }
    const [cmd, ...args] = tokens;
    if (!cmd) {
      setEntries(previous => [...previous, { id: entryId, command: value, response: 'Enter a command.' }]);
      return;
    }
    if (cmd.toLowerCase() === 'info') {
      const infoController = new AbortController();
      taskRequestsRef.current.add(infoController);
      setEntries(previous => [...previous, { id: entryId, command: value, response: 'Loading client info…' }]);
      setCommand('');
      let result;
      try {
        if (args.length > 0) throw new Error('info takes no arguments.');
        const response = await authFetch(`/rest/clients/info/${encodeURIComponent(client.client_id)}`, {
          signal: AbortSignal.any([infoController.signal, AbortSignal.timeout(15000)]),
        });
        const data = await response.json().catch(() => null);
        if (!response.ok) throw new Error(data?.error || 'Could not load client info.');
        result = formatClientInfo(data);
      } catch (error) {
        result = error instanceof Error && error.name !== 'TimeoutError' && error.name !== 'AbortError'
          ? error.message : 'Could not load client info. Please try again.';
      } finally {
        taskRequestsRef.current.delete(infoController);
      }
      if (!infoController.signal.aborted) {
        setEntries(previous => previous.map(entry => entry.id === entryId ? { ...entry, response: result } : entry));
      }
      return;
    }
    const controller = new AbortController();
    taskRequestsRef.current.add(controller);
    setEntries(previous => [...previous, { id: entryId, command: value, response: 'Creating task…' }]);
    setCommand('');
    let result;
    try {
      const response = await authFetch('/rest/tasks/new', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ cmd, args: args.map(arg => ({ type: 'string', value: arg })), client_id: client.client_id, campaign_id: currentCampaignId }),
        signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
      });
      const data = await response.json();
      if (!response.ok) throw new Error(data?.error || 'Could not create task.');
      if (!Number.isInteger(data?.task_id) || data.task_id <= 0) throw new Error('Invalid task response.');
      result = `Task queued (ID ${data.task_id}).`;
    } catch (error) {
      result = error instanceof Error && error.name !== 'TimeoutError' && error.name !== 'AbortError'
        ? error.message : 'Could not create task. Please try again.';
    } finally {
      taskRequestsRef.current.delete(controller);
    }
    if (!controller.signal.aborted) {
      setEntries(previous => previous.map(entry => entry.id === entryId ? { ...entry, response: result } : entry));
    }
  }
  return <section className="dashboard-panel shell-panel" aria-label="Shell">
    <div className="shell-context"><span>{client.name || client.hostname || `Client ${client.client_id}`}</span><button type="button" onClick={onClose} aria-label="Close command panel">Close</button></div>
    <div className="shell-output" ref={outputRef} role="log" aria-live="polite" aria-label="Shell output">
      {entries.length === 0 && <p className="shell-placeholder">Command output will appear here.</p>}
      {entries.map(entry => <div className="shell-entry" key={entry.id}>
        {entry.command != null && <div><span className="shell-prompt" aria-hidden="true">$</span> {entry.command}</div>}
        <p>{entry.response}</p>
      </div>)}
    </div>
    <form className="shell-form" onSubmit={submit}>
      <div className="shell-input-row"><span aria-hidden="true">$</span><input id="shell-command" aria-label="Command" value={command} onChange={event => setCommand(event.target.value)} autoComplete="off" spellCheck={false} placeholder="Enter a command" /><button type="submit" disabled={!command.trim()}>Enter</button></div>
    </form>
  </section>;
}

function DashboardWorkspace() {
  const { currentCampaignId } = useCampaign();
  const [shell, setShell] = useState(null);
  const [shellShare, setShellShare] = useState(50);
  const [isResizing, setIsResizing] = useState(false);
  const contentRef = useRef(null);
  const resizingRef = useRef(false);
  const activeShell = shell?.campaignId === currentCampaignId ? shell : null;

  useEffect(() => { setShell(null); }, [currentCampaignId]);

  function openShell(client) {
    setShell({ id: newEntryId(), agentId: client.client_id, campaignId: currentCampaignId, client });
  }

  function resizeAt(clientY) {
    const rect = contentRef.current?.getBoundingClientRect();
    if (!rect || rect.height <= 0) return;
    const minShell = Math.min(140, rect.height * 0.3);
    const maxShell = Math.max(minShell, rect.height - 160);
    const shellHeight = Math.max(minShell, Math.min(maxShell, rect.bottom - clientY));
    setShellShare(shellHeight / rect.height * 100);
  }

  function stopResize(event) {
    if (!resizingRef.current) return;
    resizingRef.current = false;
    setIsResizing(false);
    if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
  }

  return <main ref={contentRef} className={`dashboard-content${activeShell ? ' has-shell' : ''}${isResizing ? ' is-resizing' : ''}`} style={{ '--shell-share': `${shellShare}%` }} aria-label="Dashboard">
    <UsersPanel selectedClientId={activeShell?.agentId} onSelectClient={openShell} />
    {activeShell && <>
      <div className="shell-resizer" role="separator" aria-label="Resize command panel" aria-orientation="horizontal" aria-valuemin={15} aria-valuemax={80} aria-valuenow={Math.round(shellShare)} tabIndex={0}
        onPointerDown={event => { event.preventDefault(); resizingRef.current = true; setIsResizing(true); event.currentTarget.setPointerCapture(event.pointerId); resizeAt(event.clientY); }}
        onPointerMove={event => { if (resizingRef.current) resizeAt(event.clientY); }} onPointerUp={stopResize} onPointerCancel={stopResize}
        onKeyDown={event => { if (event.key === 'ArrowUp' || event.key === 'ArrowDown') { event.preventDefault(); setShellShare(value => Math.max(15, Math.min(80, value + (event.key === 'ArrowUp' ? 5 : -5)))); } }} />
      <ShellPanel key={activeShell.id} shell={activeShell} onClose={() => setShell(null)} />
    </>}
  </main>;
}

function ConfirmCampaignDelete({ campaign, busy, error, onCancel, onConfirm }) {
  const dialogRef = useRef(null);
  useEffect(() => {
    const dialog = dialogRef.current;
    dialog.showModal();
    return () => { if (dialog.open) dialog.close(); };
  }, []);
  return <dialog ref={dialogRef} className="campaign-delete-dialog" aria-labelledby="delete-campaign-title" aria-describedby="delete-campaign-warning" onCancel={event => { if (busy) event.preventDefault(); else onCancel(); }}>
    <h2 id="delete-campaign-title">Delete {campaign.name}?</h2>
    <p id="delete-campaign-warning">Warning: this will delete all related clients and files. Are you sure?</p>
    {error && <p className="delete-error" role="alert">{error}</p>}
    <div className="dialog-actions"><button type="button" autoFocus disabled={busy} onClick={onCancel}>No</button><button className="delete-confirm" type="button" disabled={busy} onClick={onConfirm}>{busy ? 'Deleting…' : 'Yes'}</button></div>
  </dialog>;
}

function CampaignsView() {
  const { campaigns, status, retry } = useCampaign();
  const [target, setTarget] = useState(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState('');

  async function confirmDelete() {
    if (!target || deleting) return;
    setDeleting(true);
    setDeleteError('');
    try {
      const response = await authFetch(`/rest/campaigns/delete/${encodeURIComponent(target.id)}`, {
        method: 'POST',
        signal: AbortSignal.timeout(15000),
      });
      if (!response.ok) throw new Error('Could not delete campaign. Please try again.');
      setTarget(null);
      retry();
    } catch {
      setDeleteError('Could not delete campaign. Please try again.');
    } finally {
      setDeleting(false);
    }
  }

  return <main className="campaigns-view" aria-labelledby="campaigns-title">
    <header className="campaigns-heading"><h1 id="campaigns-title">Campaigns</h1>{status === 'ready' && <span>{campaigns.length} {campaigns.length === 1 ? 'campaign' : 'campaigns'}</span>}</header>
    {status === 'loading' && <p className="campaigns-message">Loading campaigns…</p>}
    {status === 'error' && <p className="campaigns-message">Could not load campaigns. <button className="text-action" type="button" onClick={retry}>Retry</button></p>}
    {status === 'ready' && campaigns.length === 0 && <p className="campaigns-message">No campaigns yet. Use New in the top right to create one.</p>}
    {status === 'ready' && campaigns.length > 0 && <table className="campaigns-table">
      <thead><tr><th>Name</th><th>Paths</th><th>Clients</th><th>Files</th><th>Created at</th><th><span className="sr-only">Actions</span></th></tr></thead>
      <tbody>{campaigns.map(campaign => <tr key={campaign.id}>
        <td className="campaign-name">{campaign.name}</td>
        <td className="campaign-paths">{Array.isArray(campaign.paths) && campaign.paths.length > 0
          ? <ul>{campaign.paths.map((path, index) => <li key={`${index}:${path}`}>{path}</li>)}</ul>
          : '—'}</td>
        <td className="campaign-number">{campaign.total_clients ?? '—'}</td>
        <td className="campaign-number">{campaign.total_files ?? '—'}</td>
        <td>{campaign.created_at && !Number.isNaN(Date.parse(campaign.created_at)) ? new Date(campaign.created_at).toLocaleString() : '—'}</td>
        <td className="campaign-actions"><button type="button" onClick={() => { setDeleteError(''); setTarget(campaign); }}>Delete</button></td>
      </tr>)}</tbody>
    </table>}
    {target && <ConfirmCampaignDelete campaign={target} busy={deleting} error={deleteError} onCancel={() => setTarget(null)} onConfirm={confirmDelete} />}
  </main>;
}

export function Dashboard() {
  const [view, setView] = useState('dashboard');
  return <CampaignProvider>
    <AgentSocketProvider>
      <div className="dashboard-shell">
        <header className="dashboard-topbar">
          <a className="brand" href="/dashboard" aria-label="Styx home"><Logo /><span>styx</span></a>
          <nav className="top-nav" aria-label="Main navigation">
            <button className="nav-item" type="button" onClick={() => setView('dashboard')} aria-current={view === 'dashboard' ? 'page' : undefined}>Dashboard</button>
            <button className="nav-item" type="button" onClick={() => setView('campaigns')} aria-current={view === 'campaigns' ? 'page' : undefined}>Campaigns</button>
            <button className="nav-item" type="button" onClick={() => setView('files')} aria-current={view === 'files' ? 'page' : undefined}>Files</button>
            <button className="nav-item" type="button" onClick={() => setView('builder')} aria-current={view === 'builder' ? 'page' : undefined}>Builder</button>
            <button className="nav-item" type="button" disabled title="Settings is coming soon">Settings</button>
          </nav>
          <CampaignPicker />
        </header>
        {view === 'dashboard' ? <DashboardWorkspace /> : view === 'campaigns' ? <CampaignsView /> : view === 'files' ? <FilesView /> : <BuilderView />}
      </div>
    </AgentSocketProvider>
  </CampaignProvider>;
}
