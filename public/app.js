document.addEventListener('DOMContentLoaded', () => {
    // Elements
    const deployForm = document.getElementById('deploy-form');
    const deployBtn = document.getElementById('deploy-btn');
    const nodesTbody = document.getElementById('nodes-tbody');
    const refreshBtn = document.getElementById('refresh-nodes');
    const logTerminal = document.getElementById('log-terminal');
    const wsBadge = document.getElementById('ws-badge');

    // API Base URL
    const API_BASE = '/api/v1';

    // Auto load containers
    fetchContainers();

    // Event Listeners
    deployForm.addEventListener('submit', handleDeploy);
    refreshBtn.addEventListener('click', fetchContainers);

    // Form Handling
    async function handleDeploy(e) {
        e.preventDefault();
        
        const type = document.getElementById('honeypot-type').value;
        const port = document.getElementById('host-port').value;
        
        deployBtn.disabled = true;
        deployBtn.innerHTML = '<i class="fa-solid fa-spinner fa-spin"></i> Deploying...';
        
        try {
            const res = await fetch(`${API_BASE}/honeypot/deploy`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ type, port })
            });
            
            const data = await res.json();
            
            if (res.ok) {
                appendLog(`[SYSTEM] Successfully deployed ${type} container ${data.container_id.substring(0,8)} on port ${port}`, 'success-msg');
                fetchContainers(); // Refresh list
                document.getElementById('host-port').value = '';
            } else {
                appendLog(`[ERROR] Failed to deploy: ${data.error}`, 'alert-msg');
            }
        } catch (error) {
            appendLog(`[ERROR] Network error: ${error.message}`, 'alert-msg');
        } finally {
            deployBtn.disabled = false;
            deployBtn.innerHTML = '<i class="fa-solid fa-rocket"></i> Launch Honeypot';
        }
    }

    // List Containers
    async function fetchContainers() {
        nodesTbody.innerHTML = `<tr><td colspan="4" class="text-center"><i class="fa-solid fa-spinner fa-spin"></i> Loading...</td></tr>`;
        
        try {
            const res = await fetch(`${API_BASE}/honeypot/list`);
            const data = await res.json();
            
            if (!data.honeypots || data.honeypots.length === 0) {
                nodesTbody.innerHTML = `<tr><td colspan="4" class="text-center" style="color:var(--text-muted)">No active honeypots. Deploy one!</td></tr>`;
                return;
            }
            
            nodesTbody.innerHTML = '';
            data.honeypots.forEach(node => {
                const tr = document.createElement('tr');
                tr.innerHTML = `
                    <td>${node.id}</td>
                    <td>${node.type}</td>
                    <td><span class="status-tag">${node.state}</span></td>
                    <td>
                        <button class="btn btn-sm btn-danger delete-btn" data-id="${node.id}">
                            <i class="fa-solid fa-trash-can"></i> Stop
                        </button>
                    </td>
                `;
                nodesTbody.appendChild(tr);
            });

            // Add delete listeners
            document.querySelectorAll('.delete-btn').forEach(btn => {
                btn.addEventListener('click', handleDelete);
            });

        } catch (error) {
            nodesTbody.innerHTML = `<tr><td colspan="4" class="text-center" style="color:var(--secondary)">Failed to load data</td></tr>`;
        }
    }

    // Delete Container
    async function handleDelete(e) {
        const id = e.currentTarget.getAttribute('data-id');
        const btn = e.currentTarget;
        
        if (!confirm(`Are you sure you want to delete container ${id}?`)) return;

        btn.disabled = true;
        btn.innerHTML = '<i class="fa-solid fa-spinner fa-spin"></i>';

        try {
            const res = await fetch(`${API_BASE}/honeypot/${id}`, { method: 'DELETE' });
            if (res.ok) {
                appendLog(`[SYSTEM] Container ${id} removed.`, 'system-msg');
                fetchContainers();
            } else {
                const data = await res.json();
                appendLog(`[ERROR] Delete failed: ${data.error}`, 'alert-msg');
                btn.disabled = false;
                btn.innerHTML = '<i class="fa-solid fa-trash-can"></i> Stop';
            }
        } catch (error) {
            appendLog(`[ERROR] Delete network error`, 'alert-msg');
            btn.disabled = false;
        }
    }

    // Logging utility
    function appendLog(message, className = '') {
        const div = document.createElement('div');
        div.className = `log-line ${className}`;
        
        // Simple heuristic to highlight IPs
        let formattedMsg = message.replace(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g, match => `<span class="highlight">${match}</span>`);
        div.innerHTML = formattedMsg;
        
        logTerminal.appendChild(div);
        logTerminal.scrollTop = logTerminal.scrollHeight;
    }

    // --- WEBSOCKET CONNECTION ---
    function connectWebSocket() {
        // Construct WebSocket URL dynamically
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws/stream`;
        
        const ws = new WebSocket(wsUrl);

        ws.onopen = () => {
            wsBadge.className = 'badge ws-status connected';
            wsBadge.innerHTML = '<i class="fa-solid fa-circle-check"></i> Live Connected';
            appendLog('> WebSocket stream established.', 'system-msg');
        };

        ws.onmessage = (event) => {
            // event.data should be the NATS message directly
            // Format expected: {"event":"nginx", "container_id":"...", "log":"..."}
            try {
                const payload = JSON.parse(event.data);
                
                // Highlight GEO-INTEL specially
                if (payload.log && payload.log.includes("[GEO-INTEL]")) {
                    appendLog(`[GEO-INTEL] 🌍 ${payload.log.replace('[GEO-INTEL] ', '')}`, 'geo-intel-msg');
                } else {
                    appendLog(`[ALERT] <${payload.event.toUpperCase()}>: ${payload.log}`, 'alert-msg');
                }
            } catch (e) {
                // If it's not JSON
                appendLog(`[DATA] ${event.data}`, 'alert-msg');
            }
        };

        ws.onclose = () => {
            wsBadge.className = 'badge ws-status disconnected';
            wsBadge.innerHTML = '<i class="fa-solid fa-circle-xmark"></i> Disconnected';
            appendLog('> WebSocket stream disconnected. Retrying in 5s...', 'system-msg');
            setTimeout(connectWebSocket, 5000);
        };

        ws.onerror = (err) => {
            console.error('WebSocket Error', err);
            ws.close();
        };
    }

    connectWebSocket();
});
