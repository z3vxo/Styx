import React, { useEffect, useRef, useState } from 'react';
import { useCampaign } from './CampaignContext.jsx';
import { authFetch } from './authFetch.js';

const outputFormats = [
  { id: 5, extension: 'exe', label: 'Windows executable (.exe)' },
  { id: 1, extension: 'vbs', label: 'VBScript (.vbs)' },
  { id: 2, extension: 'zip', label: 'Sideload archive (.zip)' },
  { id: 3, extension: 'hta', label: 'HTML application (.hta)' },
  { id: 4, extension: 'js', label: 'JScript (.js)' },
];

function formatSize(bytes) {
  if (typeof bytes !== 'number' || bytes < 0) return '—';
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function formatDate(value) {
  return value && !Number.isNaN(Date.parse(value)) ? new Date(value).toLocaleString() : '—';
}

function browserDefaults() {
  const { protocol, hostname, port } = window.location;
  const secure = protocol === 'https:';
  return {
    domain: hostname || '127.0.0.1',
    port: port || (secure ? '443' : '80'),
    isHttps: secure ? '1' : '0',
  };
}

function NewBuildDialog({ campaignId, onClose, onBuilt }) {
  const dialogRef = useRef(null);
  const [defaults] = useState(browserDefaults);
  const [outputName, setOutputName] = useState('kratos');
  const [domain, setDomain] = useState(defaults.domain);
  const [port, setPort] = useState(defaults.port);
  const [isHttps, setIsHttps] = useState(defaults.isHttps);
  const [outputType, setOutputType] = useState('5');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    const dialog = dialogRef.current;
    dialog.showModal();
    return () => { if (dialog.open) dialog.close(); };
  }, []);

  async function build(event) {
    event.preventDefault();
    const name = outputName.trim();
    const host = domain.trim();
    const portNumber = Number(port);
    if (busy) return;
    if (!name || name === '.' || name === '..' || /[/\\\0]/.test(name)) {
      setError('Enter a file name without a path.');
      return;
    }
    if (!host) {
      setError('Enter a domain.');
      return;
    }
    if (!Number.isInteger(portNumber) || portNumber < 1 || portNumber > 65535) {
      setError('Enter a port between 1 and 65535.');
      return;
    }
    setBusy(true);
    setError('');
    try {
      const response = await authFetch('/rest/builder/build', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          campaign_id: campaignId,
          output_type: Number(outputType),
          output_name: name,
          domain: host,
          port: portNumber,
          is_https: Number(isHttps),
        }),
        signal: AbortSignal.timeout(120000),
      });
      if (!response.ok) {
        const data = await response.json().catch(() => null);
        throw new Error(data?.error || 'Could not build the agent. Please try again.');
      }
      const disposition = response.headers.get('Content-Disposition') || '';
      const match = /filename="?([^";]+)"?/i.exec(disposition);
      const extension = outputFormats.find(format => format.id === Number(outputType))?.extension ?? 'bin';
      const filename = match?.[1] || `${name}.${extension}`;
      const blob = await response.blob();
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = filename;
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.setTimeout(() => URL.revokeObjectURL(url), 0);
      onBuilt();
    } catch (cause) {
      setError(cause instanceof Error && cause.name !== 'TimeoutError' && cause.name !== 'AbortError'
        ? cause.message : 'Could not build the agent. Please try again.');
      setBusy(false);
    }
  }

  return <dialog ref={dialogRef} className="upload-dialog builder-dialog" aria-labelledby="build-title" onCancel={event => { if (busy) event.preventDefault(); else onClose(); }}>
    <h2 id="build-title">New build</h2>
    <form onSubmit={build}>
      <div className="upload-field"><label htmlFor="build-name">File name</label><input id="build-name" value={outputName} onChange={event => setOutputName(event.target.value)} maxLength={120} autoComplete="off" spellCheck={false} placeholder="kratos" required /></div>
      <div className="builder-field-row">
        <div className="upload-field"><label htmlFor="build-domain">Domain</label><input id="build-domain" value={domain} onChange={event => setDomain(event.target.value)} autoComplete="off" spellCheck={false} placeholder="example.com" required /></div>
        <div className="upload-field"><label htmlFor="build-port">Port</label><input id="build-port" type="number" min="1" max="65535" value={port} onChange={event => setPort(event.target.value)} required /></div>
      </div>
      <div className="builder-field-grid">
        <div className="upload-field"><label htmlFor="build-protocol">Protocol</label><select id="build-protocol" value={isHttps} onChange={event => setIsHttps(event.target.value)}>
          <option value="1">https</option><option value="0">http</option>
        </select></div>
        <div className="upload-field"><label htmlFor="build-format">Output</label><select id="build-format" value={outputType} onChange={event => setOutputType(event.target.value)}>
          {outputFormats.map(format => <option key={format.id} value={format.id}>{format.label}</option>)}
        </select></div>
      </div>
      {error && <p className="upload-error" role="alert">{error}</p>}
      <div className="dialog-actions"><button type="button" disabled={busy} onClick={onClose}>Cancel</button><button className="upload-confirm" type="submit" disabled={busy || !outputName.trim() || !domain.trim()}>{busy ? 'Building…' : 'Build'}</button></div>
    </form>
  </dialog>;
}

export function BuilderView() {
  const { currentCampaignId, status: campaignStatus } = useCampaign();
  const [builds, setBuilds] = useState([]);
  const [status, setStatus] = useState('idle');
  const [requestedCampaignId, setRequestedCampaignId] = useState('');
  const [attempt, setAttempt] = useState(0);
  const [showDialog, setShowDialog] = useState(false);

  useEffect(() => { setShowDialog(false); }, [currentCampaignId]);

  useEffect(() => {
    if (!currentCampaignId) return;
    const controller = new AbortController();
    setRequestedCampaignId(currentCampaignId);
    setBuilds([]);
    setStatus('loading');
    async function load() {
      try {
        const response = await authFetch(`/rest/builder/list/${encodeURIComponent(currentCampaignId)}`, {
          signal: AbortSignal.any([controller.signal, AbortSignal.timeout(15000)]),
        });
        if (!response.ok) throw new Error('Build request failed');
        const data = await response.json();
        if (!data || (data.builds !== null && !Array.isArray(data.builds))) throw new Error('Invalid build list');
        if (!controller.signal.aborted) {
          setBuilds(data.builds ?? []);
          setStatus('ready');
        }
      } catch {
        if (!controller.signal.aborted) setStatus('error');
      }
    }
    load();
    return () => controller.abort();
  }, [currentCampaignId, attempt]);

  const displayStatus = currentCampaignId ? requestedCampaignId === currentCampaignId ? status : 'loading' : campaignStatus === 'loading' ? 'loading' : 'idle';
  function built() {
    setShowDialog(false);
    setAttempt(value => value + 1);
  }

  return <main className="campaigns-view builder-view" aria-labelledby="builder-title">
    <header className="campaigns-heading files-heading"><h1 id="builder-title">Builder</h1><button type="button" disabled={!currentCampaignId || campaignStatus !== 'ready'} onClick={() => setShowDialog(true)}>New</button></header>
    {displayStatus === 'idle' && <p className="campaigns-message">choose campaign in top right</p>}
    {displayStatus === 'loading' && <p className="campaigns-message">Loading builds…</p>}
    {displayStatus === 'error' && <p className="campaigns-message">Could not load builds. <button className="text-action" type="button" onClick={() => setAttempt(value => value + 1)}>Retry</button></p>}
    {displayStatus === 'ready' && builds.length === 0 && <p className="campaigns-message">No builds for this campaign yet.</p>}
    {displayStatus === 'ready' && builds.length > 0 && <table className="campaigns-table builds-table">
      <thead><tr><th>File name</th><th>Size</th><th>Built at</th></tr></thead>
      <tbody>{builds.map((build, index) => <tr key={`${build.file_name}-${build.build_date}-${index}`}>
        <td className="campaign-name">{build.file_name || '—'}</td>
        <td>{formatSize(build.file_size)}</td>
        <td>{formatDate(build.build_date)}</td>
      </tr>)}</tbody>
    </table>}
    {showDialog && currentCampaignId && <NewBuildDialog key={currentCampaignId} campaignId={currentCampaignId} onClose={() => setShowDialog(false)} onBuilt={built} />}
  </main>;
}
