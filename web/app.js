// Aether System Monitor - Enhanced UI with Comprehensive Metrics
const API_BASE = 'http://127.0.0.1:9090/api/v1';
const WS_BASE = 'ws://127.0.0.1:9090/ws';

let refreshInterval;
let ws;
let metricsHistory = {
    timestamps: [],
    cpu: [],
    memory: [],
    network: [],
    disk: []
};
let aiHistory = [];

// Chart instances
let metricsChart;
let resourceChart;

// Initialize the application
document.addEventListener('DOMContentLoaded', () => {
    initCharts();
    fetchSystemStats();
    startAutoRefresh();
    setupEventListeners();
    connectWebSocket();
});

// Initialize WebSocket connection for real-time updates
function connectWebSocket() {
    // Skip WebSocket for now - it's not implemented yet
    console.log('WebSocket disabled - using polling only');
    return;
    
    try {
        ws = new WebSocket(WS_BASE);
        
        ws.onopen = () => {
            console.log('WebSocket connected');
            setConnectionStatus(true);
        };
        
        ws.onmessage = (event) => {
            const data = JSON.parse(event.data);
            if (data.type === 'system_metrics') {
                updateUI({ system_metrics: data.data });
            } else if (data.type === 'ai_response') {
                updateAIFeedback([data.data]);
            }
        };
        
        ws.onerror = (error) => {
            console.error('WebSocket error:', error);
            setConnectionStatus(false);
        };
        
        ws.onclose = () => {
            console.log('WebSocket disconnected, attempting reconnect...');
            setConnectionStatus(false);
            setTimeout(connectWebSocket, 5000);
        };
    } catch (error) {
        console.error('WebSocket connection failed:', error);
        setConnectionStatus(false);
    }
}

// Initialize charts
function initCharts() {
    // System Metrics Timeline Chart
    const metricsCtx = document.getElementById('metrics-chart').getContext('2d');
    metricsChart = new Chart(metricsCtx, {
        type: 'line',
        data: {
            labels: [],
            datasets: [
                {
                    label: 'CPU %',
                    data: [],
                    borderColor: 'rgb(251, 146, 60)',
                    backgroundColor: 'rgba(251, 146, 60, 0.1)',
                    tension: 0.4
                },
                {
                    label: 'Memory %',
                    data: [],
                    borderColor: 'rgb(59, 130, 246)',
                    backgroundColor: 'rgba(59, 130, 246, 0.1)',
                    tension: 0.4
                },
                {
                    label: 'Disk I/O %',
                    data: [],
                    borderColor: 'rgb(168, 85, 247)',
                    backgroundColor: 'rgba(168, 85, 247, 0.1)',
                    tension: 0.4
                }
            ]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    display: true,
                    position: 'bottom',
                    labels: { color: 'rgb(156, 163, 175)' }
                }
            },
            scales: {
                x: {
                    grid: { color: 'rgba(75, 85, 99, 0.3)' },
                    ticks: { color: 'rgb(156, 163, 175)' }
                },
                y: {
                    min: 0,
                    max: 100,
                    grid: { color: 'rgba(75, 85, 99, 0.3)' },
                    ticks: { color: 'rgb(156, 163, 175)' }
                }
            }
        }
    });

    // Resource Distribution Chart
    const resourceCtx = document.getElementById('resource-chart').getContext('2d');
    resourceChart = new Chart(resourceCtx, {
        type: 'doughnut',
        data: {
            labels: ['CPU', 'Memory', 'Network', 'Disk I/O', 'Idle'],
            datasets: [{
                data: [0, 0, 0, 0, 100],
                backgroundColor: [
                    'rgb(251, 146, 60)',
                    'rgb(59, 130, 246)',
                    'rgb(34, 197, 94)',
                    'rgb(168, 85, 247)',
                    'rgb(31, 41, 55)'
                ],
                borderWidth: 0
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'bottom',
                    labels: { color: 'rgb(156, 163, 175)' }
                }
            }
        }
    });
}

// Fetch system statistics from API
async function fetchSystemStats() {
    try {
        // Fetch status, system metrics, and AI interactions
        const [statusResponse, systemResponse, aiResponse] = await Promise.all([
            fetch(`${API_BASE}/status`),
            fetch(`${API_BASE}/system`),
            fetch(`${API_BASE}/ai/interactions`)
        ]);
        
        if (!statusResponse.ok || !systemResponse.ok) {
            throw new Error('Failed to fetch stats');
        }
        
        const statusData = await statusResponse.json();
        const systemData = await systemResponse.json();
        const aiData = aiResponse.ok ? await aiResponse.json() : { interactions: [] };
        
        // Combine the data - handle both old and new formats
        let combinedData;
        
        // Check if systemData is the new comprehensive format
        if (systemData.timestamp && systemData.cpu && systemData.memory) {
            // New comprehensive format
            combinedData = {
                ...statusData,
                system_metrics: systemData,
                ai_stats: statusData.ai || {},
                telemetry: statusData.telemetry || {}
            };
            
            // Calculate memory percentage if not provided
            if (!systemData.memory.MemUsedPercent && systemData.memory.MemTotal) {
                const used = systemData.memory.MemUsed || (systemData.memory.MemTotal - systemData.memory.MemAvailable);
                systemData.memory.MemUsedPercent = (used / systemData.memory.MemTotal) * 100;
            }
        } else {
            // Old format - fallback
            combinedData = {
                ...statusData,
                system_metrics: {
                    cpu: systemData.cpu || {},
                    memory: systemData.memory?.details || systemData.memory || {},
                    network: systemData.network || {},
                    disk: systemData.disk || {},
                    processes: systemData.processes || {},
                    system: systemData.system || {}
                },
                ai_stats: statusData.ai || {},
                telemetry: statusData.telemetry || {}
            };
            
            // Add memory percentage from old format
            if (systemData.memory?.current_percent) {
                combinedData.system_metrics.memory.MemUsedPercent = systemData.memory.current_percent;
            }
        }
        
        updateUI(combinedData, aiData);
        setConnectionStatus(true);
    } catch (error) {
        console.error('Error fetching stats:', error);
        setConnectionStatus(false);
    }
}

// Update UI with fetched data
function updateUI(data, aiData) {
    // Handle both direct system_metrics and nested structure
    const systemMetrics = data.system_metrics || data.memory || {};
    
    // CPU Metrics
    if (systemMetrics.cpu) {
        const cpu = systemMetrics.cpu;
        updateElement('cpu-percent', cpu.usage_percent?.toFixed(1) || '--');
        updateElement('cpu-bar', { style: { width: `${cpu.usage_percent || 0}%` } });
        updateElement('cpu-load', cpu.load_average ? 
            `${cpu.load_average[0].toFixed(2)}, ${cpu.load_average[1].toFixed(2)}, ${cpu.load_average[2].toFixed(2)}` : '--');
        
        // Temperature
        updateElement('sys-temp', cpu.temperature_celsius ? 
            `${cpu.temperature_celsius.toFixed(1)}°C` : '--°C');
    }
    
    // Memory Metrics (handle both new structure and legacy)
    const memData = systemMetrics.memory || systemMetrics;
    if (memData.MemUsedPercent !== undefined || memData.MemTotal !== undefined) {
        const usedPercent = memData.MemUsedPercent || 0;
        const totalGB = ((memData.MemTotal || 0) / (1024 ** 3)).toFixed(1);
        const usedGB = ((memData.MemUsed || 0) / (1024 ** 3)).toFixed(1);
        
        updateElement('memory-percent', usedPercent.toFixed(1));
        updateElement('memory-bar', { style: { width: `${usedPercent}%` } });
        updateElement('memory-used', `${usedGB}GB`);
        updateElement('memory-total', `${totalGB}GB`);
    }
    
    // Network Metrics
    if (systemMetrics.network) {
        const net = systemMetrics.network;
        updateElement('net-connections', net.active_connections || net.connections || 0);
        
        // Calculate network rates (placeholder for now)
        const rxMB = ((net.total_bytes_recv || 0) / (1024 * 1024)).toFixed(2);
        const txMB = ((net.total_bytes_sent || 0) / (1024 * 1024)).toFixed(2);
        updateElement('net-rx', `${rxMB} MB`);
        updateElement('net-tx', `${txMB} MB`);
        
        // Update network interfaces
        updateNetworkInterfaces(net.interfaces || []);
    }
    
    // Disk Metrics
    if (systemMetrics.disk) {
        const disk = systemMetrics.disk;
        const readMB = ((disk.read_bytes || 0) / (1024 * 1024)).toFixed(2);
        const writeMB = ((disk.write_bytes || 0) / (1024 * 1024)).toFixed(2);
        const totalIOPS = (disk.total_reads || 0) + (disk.total_writes || 0);
        
        updateElement('disk-read', `${readMB} MB`);
        updateElement('disk-write', `${writeMB} MB`);
        updateElement('disk-iops', formatNumber(totalIOPS));
        
        // Update disk devices
        updateDiskDevices(disk.devices || []);
    }
    
    // Process Metrics
    if (systemMetrics.processes) {
        const proc = systemMetrics.processes;
        updateElement('proc-running', proc.running_count || 0);
        updateElement('proc-sleeping', proc.sleeping_count || 0);
        updateElement('proc-zombie', proc.zombie_count || 0);
        updateElement('proc-threads', proc.thread_count || systemMetrics.cpu?.thread_count || '--');
        
        // Update top processes
        updateTopProcesses(proc.top_cpu_processes || proc.top_memory_processes || []);
    }
    
    // System Info
    if (systemMetrics.system) {
        const sys = systemMetrics.system;
        updateElement('sys-hostname', sys.hostname || '--');
        updateElement('sys-uptime', formatUptime(sys.uptime_seconds || 0));
        updateElement('sys-kernel', sys.kernel_version ? 
            sys.kernel_version.split(' ')[2] : '--');
    }
    
    // AI Metrics
    const aiStats = data.ai_stats || data.inference_stats || {};
    
    // Calculate calls per hour from interactions
    let callsPerHour = 0;
    if (aiData && aiData.interactions && aiData.interactions.length > 0) {
        // Get interactions from last hour
        const oneHourAgo = new Date(Date.now() - 60 * 60 * 1000);
        const recentCalls = aiData.interactions.filter(i => 
            new Date(i.timestamp) > oneHourAgo
        ).length;
        callsPerHour = recentCalls;
        
        // Update last time from most recent interaction
        const lastInteraction = aiData.interactions[aiData.interactions.length - 1];
        updateElement('ai-last-time', formatTimeAgo(lastInteraction.timestamp));
    } else {
        updateElement('ai-last-time', 'Never');
    }
    
    updateElement('ai-calls', callsPerHour || aiStats.requests_per_hour || aiStats.total_requests || 0);
    
    // Show AI decision as status
    let aiStatus = 'IDLE';
    if (aiData && aiData.interactions && aiData.interactions.length > 0) {
        const lastInteraction = aiData.interactions[aiData.interactions.length - 1];
        const timeSinceLastAnalysis = Date.now() - new Date(lastInteraction.timestamp);
        
        // Show the AI's decision (maintain, optimize, alert, etc.)
        if (lastInteraction.decision) {
            aiStatus = lastInteraction.decision.toUpperCase();
        } else if (timeSinceLastAnalysis < 5000) {
            aiStatus = 'ANALYZING';
        } else if (timeSinceLastAnalysis < 40000) {  // Within 40 seconds (accounting for 30s interval)
            aiStatus = 'MONITORING';
        } else {
            aiStatus = 'IDLE';
        }
    }
    updateElement('ai-status', aiStatus);
    
    // Update AI feedback from interactions data
    if (aiData && aiData.interactions && aiData.interactions.length > 0) {
        // Take last 20 interactions for display
        const recentInteractions = aiData.interactions.slice(-20);
        
        // Transform interactions to feedback format
        const aiResponses = recentInteractions.map(interaction => ({
            timestamp: interaction.timestamp,
            severity: determineAISeverity(interaction),
            response: interaction.response || 'System monitoring active',
            analysis: interaction.response || 'Analyzing system metrics...',
            decision: interaction.decision || 'maintain',
            context: interaction.context,
            query: interaction.query,
            metrics: {
                cpu: (interaction.input_data?.cpu?.usage_percent || 0).toFixed(1) + '%',
                memory: (interaction.input_data?.memory?.MemUsedPercent || 0).toFixed(1) + '%',
                response_time: (interaction.response_time_seconds || 0).toFixed(2) + 's'
            }
        }));
        updateAIFeedback(aiResponses);
    }
    
    // Update charts
    updateCharts(systemMetrics);
    
    // Check for AI alerts
    checkAIAlerts(systemMetrics);
}

// Update network interfaces display
function updateNetworkInterfaces(interfaces) {
    const container = document.getElementById('network-interfaces');
    if (!container) return;
    
    container.innerHTML = '';
    
    interfaces.slice(0, 6).forEach(iface => {
        const div = document.createElement('div');
        div.className = 'bg-gray-700 rounded p-3';
        div.innerHTML = `
            <div class="flex items-center justify-between mb-2">
                <span class="font-semibold text-sm">${iface.name}</span>
                <span class="text-xs px-2 py-1 rounded ${
                    iface.status === 'up' ? 'bg-green-900 text-green-300' : 'bg-gray-600 text-gray-400'
                }">${iface.status || 'unknown'}</span>
            </div>
            <div class="space-y-1 text-xs">
                <div class="flex justify-between">
                    <span class="text-gray-400">RX:</span>
                    <span>${formatBytes(iface.bytes_recv || 0)}</span>
                </div>
                <div class="flex justify-between">
                    <span class="text-gray-400">TX:</span>
                    <span>${formatBytes(iface.bytes_sent || 0)}</span>
                </div>
            </div>
        `;
        container.appendChild(div);
    });
}

// Update disk devices display
function updateDiskDevices(devices) {
    const container = document.getElementById('disk-devices');
    if (!container) return;
    
    container.innerHTML = '';
    
    devices.slice(0, 6).forEach(device => {
        const div = document.createElement('div');
        div.className = 'bg-gray-700 rounded p-3';
        const usagePercent = device.usage_percent || 0;
        const usageColor = usagePercent > 80 ? 'bg-red-500' : 
                          usagePercent > 60 ? 'bg-yellow-500' : 'bg-green-500';
        
        div.innerHTML = `
            <div class="mb-2">
                <span class="font-semibold text-sm">${device.name}</span>
            </div>
            <div class="space-y-2">
                <div>
                    <div class="flex justify-between text-xs mb-1">
                        <span>${formatBytes((device.total_space_bytes || 0) - (device.free_space_bytes || 0))} used</span>
                        <span>${usagePercent.toFixed(1)}%</span>
                    </div>
                    <div class="w-full bg-gray-600 rounded-full h-2">
                        <div class="${usageColor} h-2 rounded-full transition-all duration-500" 
                             style="width: ${usagePercent}%"></div>
                    </div>
                </div>
                <div class="grid grid-cols-2 gap-2 text-xs">
                    <div>
                        <span class="text-gray-400">R:</span>
                        <span class="ml-1">${device.read_rate_mbps || 0} MB/s</span>
                    </div>
                    <div>
                        <span class="text-gray-400">W:</span>
                        <span class="ml-1">${device.write_rate_mbps || 0} MB/s</span>
                    </div>
                </div>
            </div>
        `;
        container.appendChild(div);
    });
}

// Update top processes display
function updateTopProcesses(processes) {
    const container = document.getElementById('top-processes');
    if (!container) return;
    
    container.innerHTML = '';
    
    processes.slice(0, 5).forEach(proc => {
        const div = document.createElement('div');
        div.className = 'flex justify-between items-center py-1 border-b border-gray-700 last:border-0';
        div.innerHTML = `
            <span class="truncate mr-2">${proc.name || 'unknown'}</span>
            <div class="flex items-center space-x-2">
                <span class="text-orange-400">${(proc.cpu_percent || 0).toFixed(1)}%</span>
                <span class="text-blue-400">${formatBytes(proc.memory_rss_bytes || 0)}</span>
            </div>
        `;
        container.appendChild(div);
    });
}

// Update AI feedback section
function updateAIFeedback(responses) {
    const container = document.getElementById('ai-feedback');
    if (!container) return;
    
    // Add new responses to history
    responses.forEach(response => {
        if (!aiHistory.find(r => r.timestamp === response.timestamp)) {
            aiHistory.unshift(response);
        }
    });
    
    // Keep only last 50 entries
    aiHistory = aiHistory.slice(0, 50);
    
    // Clear and rebuild display
    container.innerHTML = '';
    
    if (aiHistory.length === 0) {
        container.innerHTML = `
            <div class="text-gray-500 text-center py-8">
                <svg class="w-12 h-12 mx-auto mb-2 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4"></path>
                </svg>
                <p>No AI analysis yet. System monitoring active.</p>
            </div>
        `;
        return;
    }
    
    aiHistory.forEach(item => {
        const div = document.createElement('div');
        const severity = item.severity || 'info';
        const severityColors = {
            'critical': 'bg-red-900 border-red-700',
            'high': 'bg-red-900 border-red-700',
            'warning': 'bg-yellow-900 border-yellow-700',
            'medium': 'bg-yellow-900 border-yellow-700',
            'info': 'bg-blue-900 border-blue-700',
            'low': 'bg-green-900 border-green-700',
            'success': 'bg-green-900 border-green-700'
        };
        
        div.className = `${severityColors[severity] || 'bg-gray-700 border-gray-600'} border rounded p-3 mb-2`;
        
        const timestamp = item.timestamp ? formatTimeAgo(item.timestamp) : 'Unknown time';
        let message = item.response || item.analysis || item.message || item.description || 'System analysis in progress...';
        
        // Truncate long responses and extract key info
        if (message.length > 200) {
            // Try to extract the most relevant part
            if (message.includes('Action needed?')) {
                message = 'System analyzed. No immediate action required.';
            } else if (message.includes('**')) {
                // Extract first bold section if available
                const match = message.match(/\*\*(.*?)\*\*/);
                if (match) message = match[1];
                else message = message.substring(0, 200) + '...';
            } else {
                message = message.substring(0, 200) + '...';
            }
        }
        
        const action = item.action || item.decision || '';
        
        div.innerHTML = `
            <div class="flex items-start justify-between mb-2">
                <div class="flex items-center">
                    <span class="text-xs font-semibold uppercase tracking-wider mr-2">${severity}</span>
                    <span class="text-xs text-gray-400">${timestamp}</span>
                </div>
                ${action ? `<span class="text-xs px-2 py-1 bg-gray-800 rounded">${action}</span>` : ''}
            </div>
            <p class="text-sm mb-2">${message}</p>
            ${item.recommendations && item.recommendations.length > 0 ? `
                <div class="mt-2 pt-2 border-t border-gray-700">
                    <p class="text-xs text-gray-400 mb-1">Recommendations:</p>
                    <ul class="text-xs space-y-1">
                        ${item.recommendations.map(rec => `<li class="ml-3">• ${rec}</li>`).join('')}
                    </ul>
                </div>
            ` : ''}
            ${item.metrics ? `
                <div class="mt-2 grid grid-cols-2 gap-2 text-xs">
                    ${Object.entries(item.metrics).map(([key, value]) => `
                        <div class="flex justify-between">
                            <span class="text-gray-400">${key}:</span>
                            <span>${value}</span>
                        </div>
                    `).join('')}
                </div>
            ` : ''}
        `;
        container.appendChild(div);
    });
}

// Update charts with new data
function updateCharts(metrics) {
    if (!metrics || !metricsChart || !resourceChart) return;
    
    const timestamp = new Date().toLocaleTimeString();
    
    // Add to history
    metricsHistory.timestamps.push(timestamp);
    metricsHistory.cpu.push(metrics.cpu?.usage_percent || 0);
    metricsHistory.memory.push(metrics.memory?.MemUsedPercent || metrics.MemUsedPercent || 0);
    metricsHistory.disk.push(metrics.disk?.io_utilization_percent || 0);
    
    // Keep only last 20 data points
    const maxPoints = 20;
    if (metricsHistory.timestamps.length > maxPoints) {
        metricsHistory.timestamps = metricsHistory.timestamps.slice(-maxPoints);
        metricsHistory.cpu = metricsHistory.cpu.slice(-maxPoints);
        metricsHistory.memory = metricsHistory.memory.slice(-maxPoints);
        metricsHistory.disk = metricsHistory.disk.slice(-maxPoints);
    }
    
    // Update timeline chart
    metricsChart.data.labels = metricsHistory.timestamps;
    metricsChart.data.datasets[0].data = metricsHistory.cpu;
    metricsChart.data.datasets[1].data = metricsHistory.memory;
    metricsChart.data.datasets[2].data = metricsHistory.disk;
    metricsChart.update('none'); // No animation for smoother updates
    
    // Update resource distribution chart
    const cpuUsage = metrics.cpu?.usage_percent || 0;
    const memUsage = metrics.memory?.MemUsedPercent || metrics.MemUsedPercent || 0;
    const networkUsage = 5; // Placeholder - would calculate from bandwidth
    const diskUsage = metrics.disk?.io_utilization_percent || 0;
    const idle = Math.max(0, 100 - cpuUsage - memUsage - networkUsage - diskUsage);
    
    resourceChart.data.datasets[0].data = [cpuUsage, memUsage, networkUsage, diskUsage, idle];
    resourceChart.update('none');
}

// Check for AI alerts based on metrics
function checkAIAlerts(metrics) {
    const alertBanner = document.getElementById('ai-alert');
    const alertText = document.getElementById('ai-alert-text');
    
    if (!alertBanner || !alertText) return;
    
    let showAlert = false;
    let alertMessage = '';
    
    // Check for critical conditions
    if (metrics.cpu?.usage_percent > 90) {
        showAlert = true;
        alertMessage = 'Critical CPU usage detected. AI analysis recommended.';
    } else if ((metrics.memory?.MemUsedPercent || metrics.MemUsedPercent) > 90) {
        showAlert = true;
        alertMessage = 'Critical memory usage detected. System optimization may be required.';
    } else if (metrics.processes?.zombie_count > 10) {
        showAlert = true;
        alertMessage = `High number of zombie processes (${metrics.processes.zombie_count}). Cleanup recommended.`;
    }
    
    if (showAlert) {
        alertText.textContent = alertMessage;
        alertBanner.classList.remove('hidden');
    }
}

// Helper functions
function determineAISeverity(interaction) {
    // Determine severity based on system metrics
    const cpu = interaction.input_data?.cpu?.usage_percent || 0;
    const memory = interaction.input_data?.memory?.MemUsedPercent || 0;
    
    if (cpu > 90 || memory > 90) return 'critical';
    if (cpu > 70 || memory > 70) return 'warning';
    if (cpu > 50 || memory > 50) return 'medium';
    return 'info';
}

function updateElement(id, value) {
    const element = document.getElementById(id);
    if (element) {
        if (typeof value === 'object' && value.style) {
            Object.assign(element.style, value.style);
        } else {
            element.textContent = value;
        }
    }
}

function setConnectionStatus(connected) {
    const dot = document.getElementById('status-dot');
    const text = document.getElementById('status-text');
    
    if (dot && text) {
        if (connected) {
            dot.className = 'w-3 h-3 bg-green-500 rounded-full animate-pulse';
            text.textContent = 'Connected';
        } else {
            dot.className = 'w-3 h-3 bg-red-500 rounded-full';
            text.textContent = 'Disconnected';
        }
    }
}

function formatBytes(bytes) {
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    if (bytes === 0) return '0 B';
    const i = Math.floor(Math.log(bytes) / Math.log(1024));
    return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${sizes[i]}`;
}

function formatNumber(num) {
    if (num >= 1e9) return `${(num / 1e9).toFixed(1)}B`;
    if (num >= 1e6) return `${(num / 1e6).toFixed(1)}M`;
    if (num >= 1e3) return `${(num / 1e3).toFixed(1)}K`;
    return num.toString();
}

function formatUptime(seconds) {
    const days = Math.floor(seconds / 86400);
    const hours = Math.floor((seconds % 86400) / 3600);
    const mins = Math.floor((seconds % 3600) / 60);
    
    if (days > 0) return `${days}d ${hours}h`;
    if (hours > 0) return `${hours}h ${mins}m`;
    return `${mins}m`;
}

function formatTimeAgo(timestamp) {
    const date = new Date(timestamp);
    const now = new Date();
    const seconds = Math.floor((now - date) / 1000);
    
    if (seconds < 60) return 'just now';
    if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
    if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
    return `${Math.floor(seconds / 86400)}d ago`;
}

// Auto-refresh functionality
function startAutoRefresh() {
    refreshInterval = setInterval(fetchSystemStats, 5000); // Refresh every 5 seconds
}

function stopAutoRefresh() {
    if (refreshInterval) {
        clearInterval(refreshInterval);
        refreshInterval = null;
    }
}

// Event listeners
function setupEventListeners() {
    // Refresh button
    const refreshBtn = document.getElementById('refresh-btn');
    if (refreshBtn) {
        refreshBtn.addEventListener('click', fetchSystemStats);
    }
    
    // Clear AI log
    const clearBtn = document.getElementById('clear-ai-log');
    if (clearBtn) {
        clearBtn.addEventListener('click', () => {
            aiHistory = [];
            updateAIFeedback([]);
        });
    }
    
    // Export AI log
    const exportBtn = document.getElementById('export-ai-log');
    if (exportBtn) {
        exportBtn.addEventListener('click', () => {
            const blob = new Blob([JSON.stringify(aiHistory, null, 2)], { type: 'application/json' });
            const url = URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = `ai-analysis-${new Date().toISOString()}.json`;
            a.click();
            URL.revokeObjectURL(url);
        });
    }
    
    // Handle visibility change for auto-refresh
    document.addEventListener('visibilitychange', () => {
        if (document.hidden) {
            stopAutoRefresh();
        } else {
            startAutoRefresh();
            fetchSystemStats();
        }
    });
}