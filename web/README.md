# Aether System Monitor - Web UI

## Access Information
- **URL**: http://localhost:8082
- **Default Port**: 8082 (configurable)
- **API Endpoint**: http://127.0.0.1:9090/api/v1/stats

## Starting the UI

### Option 1: Using the script
```bash
./scripts/serve-ui.sh        # Uses default port 8082
./scripts/serve-ui.sh 8083   # Use custom port
```

### Option 2: Direct Python server
```bash
cd web
python3 -m http.server 8082
```

## Features

### Real-Time System Metrics
- **CPU**: Usage percentage, load average, temperature
- **Memory**: Used/Total with percentage bars
- **Network**: Interface status, traffic statistics
- **Disk I/O**: Read/Write rates, IOPS, device usage
- **Processes**: Running, sleeping, zombie counts

### AI Integration
- Live AI analysis feedback panel
- Severity-based alert system
- Recommendations display
- Export AI logs as JSON
- Alert banner for critical conditions

### Visual Components
- System metrics timeline chart (CPU, Memory, Disk)
- Resource distribution doughnut chart
- Network interface cards
- Storage device visualization
- Top processes by CPU/Memory usage

### Interactive Features
- WebSocket support for real-time updates
- 5-second auto-refresh
- Manual refresh button
- Clear and export logs
- Responsive dark theme design

## System Requirements
- Modern web browser (Chrome, Firefox, Safari, Edge)
- JavaScript enabled
- Aether daemon running on same machine

## Troubleshooting

### UI Not Loading
1. Check daemon is running: `ps aux | grep aetherd`
2. Verify API endpoint: `curl http://127.0.0.1:9090/api/v1/stats`
3. Check port availability: `lsof -i :8082`

### No Data Displayed
- Ensure Aether daemon is running
- Check browser console for errors (F12)
- Verify WebSocket connection in Network tab

### Port Already in Use
Change the port in serve-ui.sh or use:
```bash
./scripts/serve-ui.sh 8083  # Different port
```

## Development
- UI files: `/web/index.html`, `/web/app.js`, `/web/styles.css`
- API integration: See `app.js` for endpoint configuration
- Charts: Using Chart.js library
- Styling: Tailwind CSS via CDN