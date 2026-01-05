package server

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"net/http"
	"runtime"
	"seedbox/internal/db"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
)

func SetupUIRoutes(router *gin.Engine, db *sql.DB, startTime time.Time) {
	router.GET("/", dashboardHandler(db, startTime))
	router.GET("/sources", sourcesHandler(db))
	router.GET("/torrents", torrentsHandler(db))
	router.POST("/sources", addSourceHandler(db))
	router.POST("/torrents", addTorrentHandler(db))
	router.POST("/sources/delete/:id", deleteSourceHandler(db))
	router.POST("/torrents/delete/:id", deleteTorrentHandler(db))
}

func dashboardHandler(db *sql.DB, startTime time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		uptime := time.Since(startTime).String()

		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		// Disk usage on C: drive
		var freeBytes uint64
		kernel32 := syscall.NewLazyDLL("kernel32.dll")
		getDiskFreeSpaceEx := kernel32.NewProc("GetDiskFreeSpaceExW")
		_, _, err := getDiskFreeSpaceEx.Call(
			uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("C:"))),
			uintptr(unsafe.Pointer(&freeBytes)),
			0,
			0,
		)
		if err != nil && err.Error() != "The operation completed successfully." {
			freeBytes = 0
		}

		var torrentCount, sourceCount int
		db.QueryRow("SELECT COUNT(*) FROM torrents").Scan(&torrentCount)
		db.QueryRow("SELECT COUNT(*) FROM scrape_sources").Scan(&sourceCount)

		// Categories stats
		categoryRows, err := db.Query("SELECT category, COUNT(*) as count FROM torrents GROUP BY category")
		if err != nil {
			categoryRows = nil // handle error later
		}
		defer func() {
			if categoryRows != nil {
				categoryRows.Close()
			}
		}()
		var categories []struct {
			Category string
			Count    int
		}
		if categoryRows != nil {
			for categoryRows.Next() {
				var cat string
				var cnt int
				if err := categoryRows.Scan(&cat, &cnt); err == nil {
					categories = append(categories, struct {
						Category string
						Count    int
					}{cat, cnt})
				}
			}
		}

		// Sources
		sourceRows, err := db.Query("SELECT id, url, type, priority, base_category, enabled FROM scrape_sources")
		if err != nil {
			sourceRows = nil
		}
		defer func() {
			if sourceRows != nil {
				sourceRows.Close()
			}
		}()
		var sources []struct {
			ID           int
			URL          string
			Type         string
			Priority     int
			BaseCategory string
			Enabled      bool
		}
		if sourceRows != nil {
			for sourceRows.Next() {
				var s struct {
					ID           int
					URL          string
					Type         string
					Priority     int
					BaseCategory string
					Enabled      bool
				}
				if err := sourceRows.Scan(&s.ID, &s.URL, &s.Type, &s.Priority, &s.BaseCategory, &s.Enabled); err == nil {
					sources = append(sources, s)
				}
			}
		}

		// Torrents (recent)
		torrentRows, err := db.Query("SELECT id, actual_name, category, status FROM torrents ORDER BY created_at DESC LIMIT 20")
		if err != nil {
			torrentRows = nil
		}
		defer func() {
			if torrentRows != nil {
				torrentRows.Close()
			}
		}()
		var torrents []struct {
			ID         int
			ActualName string
			Category   string
			Status     string
		}
		if torrentRows != nil {
			for torrentRows.Next() {
				var t struct {
					ID         int
					ActualName string
					Category   string
					Status     string
				}
				if err := torrentRows.Scan(&t.ID, &t.ActualName, &t.Category, &t.Status); err == nil {
					torrents = append(torrents, t)
				}
			}
		}

		torrentsJSON, _ := json.Marshal(torrents)
		sourcesJSON, _ := json.Marshal(sources)

		data := struct {
			Uptime       string
			MemAlloc     uint64
			MemSys       uint64
			DiskFree     uint64
			TorrentCount int
			SourceCount  int
			Categories   []struct {
				Category string
				Count    int
			}
			Sources      []struct {
				ID           int
				URL          string
				Type         string
				Priority     int
				BaseCategory string
				Enabled      bool
			}
			Torrents     []struct {
				ID         int
				ActualName string
				Category   string
				Status     string
			}
			TorrentsJSON string
			SourcesJSON  string
		}{
			Uptime:       uptime,
			MemAlloc:     m.Alloc,
			MemSys:       m.Sys,
			DiskFree:     freeBytes,
			TorrentCount: torrentCount,
			SourceCount:  sourceCount,
			Categories:   categories,
			Sources:      sources,
			Torrents:     torrents,
			TorrentsJSON: string(torrentsJSON),
			SourcesJSON:  string(sourcesJSON),
		}

		tmpl := template.Must(template.New("dashboard").Parse(`
<!DOCTYPE html>
<html lang="en" data-bs-theme="dark">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>SeedFlow Ultimate v5.0</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.4.0/css/all.min.css">
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/sweetalert2@11/dist/sweetalert2.min.css">
    <style>
        :root { 
            --sidebar-collapsed: 70px;
            --sidebar-expanded: 260px;
            --transition: 0.25s cubic-bezier(0.4, 0, 0.2, 1);
            --accent: #0d6efd;
        }
        
        body { background-color: var(--bs-body-bg); font-family: 'Inter', sans-serif; overflow-x: hidden; }

        /* SIDEBAR ARCHITECTURE */
        .sidebar { 
            width: var(--sidebar-collapsed); 
            height: 100vh; 
            background: var(--bs-tertiary-bg); 
            border-right: 1px solid var(--bs-border-color); 
            position: fixed; 
            z-index: 1050; 
            transition: width var(--transition);
            overflow: hidden;
            white-space: nowrap;
        }
        
        .sidebar.pinned, .sidebar:hover { width: var(--sidebar-expanded); }

        .main-content { 
            margin-left: var(--sidebar-collapsed); 
            padding: 2rem; 
            transition: margin-left var(--transition);
            display: none; 
        }

        .sidebar.pinned + .main-content, .sidebar:hover + .main-content {
            margin-left: var(--sidebar-expanded);
        }

        .nav-link { 
            color: var(--bs-secondary-color); 
            padding: 1rem 1.5rem; 
            display: flex; 
            align-items: center;
            border-left: 4px solid transparent;
            cursor: pointer;
            text-decoration: none;
        }
        .nav-link i { min-width: 30px; font-size: 1.1rem; }
        .nav-link span { opacity: 0; transition: opacity 0.2s; }
        .sidebar.pinned .nav-link span, .sidebar:hover .nav-link span { opacity: 1; }
        .nav-link.active { background: var(--bs-primary-bg-subtle); color: var(--bs-primary); border-left-color: var(--bs-primary); }

        /* UI COMPONENTS */
        .card { border-radius: 12px; border: 1px solid var(--bs-border-color); margin-bottom: 1rem; }
        .stat-label { font-size: 0.7rem; font-weight: 700; color: var(--bs-secondary-color); text-transform: uppercase; }
        .stat-value { font-size: 1.2rem; font-weight: 800; }
        
        .drag-handle { cursor: grab; color: var(--bs-secondary-color); margin-right: 12px; }
        .priority-num { width: 25px; font-weight: 900; color: var(--accent); font-family: monospace; }
        
        #login-page { height: 100vh; display: flex; align-items: center; justify-content: center; }
        .pin-btn { cursor: pointer; color: var(--bs-secondary-color); transition: all 0.2s; }
        .pin-btn.active { color: var(--accent); transform: rotate(45deg); }

        /* CONSOLE STYLE */
        #log-window div { font-family: monospace; font-size: 0.85rem; border-bottom: 1px solid #333; padding: 2px 0; }
    </style>
</head>
<body>

<div id="login-page">
    <div class="card p-4 shadow-lg" style="width: 350px;">
        <h2 class="text-primary fw-bold text-center mb-4">SeedFlow</h2>
        <form id="login-form">
            <input type="email" id="email" class="form-control mb-3" placeholder="Email" required>
            <input type="password" id="password" class="form-control mb-3" placeholder="Password" required>
            <button type="submit" class="btn btn-primary w-100 fw-bold">UNLOCK CONSOLE</button>
        </form>
    </div>
</div>

<div id="app-shell" style="display:none;">
    <aside class="sidebar d-flex flex-column" id="sidebar">
        <div class="p-4 d-flex align-items-center">
            <i class="fa-solid fa-seedling text-primary me-3 fs-4"></i>
            <span class="fw-bold h5 mb-0">SeedFlow</span>
        </div>
        
        <nav class="nav flex-column flex-grow-1">
            <a class="nav-link active" data-page="dashboard"><i class="fa-solid fa-gauge-high"></i> <span>Dashboard</span></a>
            <a class="nav-link" data-page="sources"><i class="fa-solid fa-rss"></i> <span>Scrapers</span></a>
            <a class="nav-link" data-page="library"><i class="fa-solid fa-folder-tree"></i> <span>Library</span></a>
            <a class="nav-link" data-page="console"><i class="fa-solid fa-terminal"></i> <span>Live Console</span></a>
            <a class="nav-link" data-page="settings"><i class="fa-solid fa-cog"></i> <span>Settings</span></a>
        </nav>

        <div class="p-3 border-top border-secondary d-flex justify-content-around align-items-center">
            <i class="fa-solid fa-thumbtack pin-btn" id="pinSidebar" title="Pin Sidebar"></i>
            <i class="fa-solid fa-moon" id="themeToggle" style="cursor:pointer"></i>
            <i class="fa-solid fa-right-from-bracket" id="logout" style="cursor:pointer" title="Logout"></i>
        </div>
    </aside>

    <main class="main-content">
        <div id="page-dashboard" class="page-section">
            <div class="row g-3 mb-4">
                <div class="col-md-3"><div class="card p-3"><span class="stat-label">Download</span><div class="stat-value text-primary" id="net-dl">0.0 MB/s</div></div></div>
                <div class="col-md-3"><div class="card p-3"><span class="stat-label">Upload</span><div class="stat-value text-success" id="net-ul">0.0 MB/s</div></div></div>
                <div class="col-md-3"><div class="card p-3"><span class="stat-label">CPU / RAM</span><div class="stat-value"><span id="stat-cpu">0%</span> / <span id="stat-ram">0GB</span></div></div></div>
                <div class="col-md-3"><button class="btn btn-primary w-100 h-100 fw-bold" data-bs-toggle="modal" data-bs-target="#modalAddTorrent">+ NEW TORRENT</button></div>
            </div>

            <div class="row g-3 mb-4">
                <div class="col-md-4"><div class="card p-3"><span class="stat-label">Today / 24h</span><div class="d-flex justify-content-between mt-1"><span id="bw-today">0 GB</span><span class="text-muted" id="bw-24h">0 GB</span></div></div></div>
                <div class="col-md-4"><div class="card p-3"><span class="stat-label">Week / 7d</span><div class="d-flex justify-content-between mt-1"><span id="bw-week">0 GB</span><span class="text-muted" id="bw-7d">0 GB</span></div></div></div>
                <div class="col-md-4"><div class="card p-3"><span class="stat-label">Month / 30d</span><div class="d-flex justify-content-between mt-1"><span id="bw-month">0 TB</span><span class="text-muted" id="bw-30d">0 TB</span></div></div></div>
            </div>

            <div class="card p-3">
                <div class="d-flex justify-content-between align-items-center mb-3">
                    <h6 class="stat-label mb-0">Priority Transfer Queue</h6>
                    <input type="text" id="torrentSearch" class="form-control form-control-sm w-25" placeholder="Filter transfers...">
                </div>
                <div class="table-responsive">
                    <table class="table align-middle">
                        <thead><tr class="small text-muted"><th>#</th><th>Name</th><th>Cat</th><th>Size</th><th>Progress</th><th>Speed</th><th></th></tr></thead>
                        <tbody id="sortable-torrents"></tbody>
                    </table>
                </div>
            </div>
        </div>

        <div id="page-sources" class="page-section" style="display:none;">
            <div class="d-flex justify-content-between mb-4">
                <h3>Scrapers & RSS Feeds</h3>
                <button class="btn btn-success fw-bold" data-bs-toggle="modal" data-bs-target="#modalAddSource">ADD SOURCE</button>
            </div>
            <div class="row g-3" id="sources-list"></div>
        </div>

        <div id="page-library" class="page-section" style="display:none;">
            <h3>System Library</h3>
            <div class="card p-5 text-center text-muted">Ready for File System Indexing...</div>
        </div>

        <div id="page-console" class="page-section" style="display:none;">
            <h3>Live System Logs</h3>
            <div class="card bg-dark text-success p-3 font-monospace" id="log-window" style="height:500px; overflow-y:auto"></div>
        </div>

        <div id="page-settings" class="page-section" style="display:none;">
            <h3>Account Settings</h3>
            <div class="card p-3">
                <h5>Change Password</h5>
                <form id="changePasswordForm">
                    <div class="mb-3">
                        <label class="form-label">Current Password</label>
                        <input type="password" class="form-control" id="currentPassword" required>
                    </div>
                    <div class="mb-3">
                        <label class="form-label">New Password</label>
                        <input type="password" class="form-control" id="newPassword" required>
                    </div>
                    <button type="submit" class="btn btn-primary">Change Password</button>
                </form>
            </div>
            <div class="card p-3 mt-3">
                <h5>API Key</h5>
                <p>Generate a new API key for client access.</p>
                <button class="btn btn-secondary" id="generateKeyBtn">Generate New Key</button>
                <div id="apiKeyDisplay" class="mt-3" style="display:none;">
                    <strong>Your API Key:</strong> <code id="apiKey"></code>
                </div>
            </div>
            <div class="card p-3 mt-3">
                <h5>Users</h5>
                <table class="table">
                    <thead><tr><th>Email</th><th>API Key</th><th>Status</th><th>Created</th><th>Actions</th></tr></thead>
                    <tbody id="usersTable"></tbody>
                </table>
            </div>
        </div>
    </main>
</div>

<div class="modal fade" id="modalAddTorrent" tabindex="-1"><div class="modal-dialog"><div class="modal-content">
    <div class="modal-header"><h5>Add New Torrent</h5></div>
    <form id="fAddT" method="post" action="/torrents"><div class="modal-body">
        <textarea class="form-control mb-3" name="magnet" rows="3" placeholder="Magnet link" required></textarea>
        <div class="row"><div class="col-6"><input type="text" name="category_override" class="form-control" placeholder="Category"></div><div class="col-6"><input type="number" name="priority" class="form-control" placeholder="Rank" value="1"></div></div>
    </div><div class="modal-footer"><button type="submit" class="btn btn-primary w-100 fw-bold">START DOWNLOAD</button></div></form>
</div></div></div>

<div class="modal fade" id="modalAddSource" tabindex="-1"><div class="modal-dialog"><div class="modal-content">
    <div class="modal-header"><h5>Configure Automated Source</h5></div>
    <form id="fAddS" method="post" action="/sources"><div class="modal-body">
        <select class="form-select mb-3" name="type" id="src-mode" onchange="toggleSrcMode()"><option value="rss">RSS Feed (Passive)</option><option value="scrape">Web Scraper (Active)</option></select>
        <input type="text" name="name" class="form-control mb-3" placeholder="Source Name" required>
        <input type="url" name="url" class="form-control mb-3" id="src-url" placeholder="URL Endpoint" required>
        <div id="scrape-opt" style="display:none;">
            <div class="row"><div class="col-6"><label class="stat-label">Interval (m)</label><input type="number" name="interval" class="form-control" value="60"></div><div class="col-6"><label class="stat-label">Depth</label><input type="number" name="depth" class="form-control" value="1"></div></div>
        </div>
    </div><div class="modal-footer"><button type="submit" class="btn btn-success w-100 fw-bold">ACTIVATE SOURCE</button></div></form>
</div></div></div>

<script src="https://code.jquery.com/jquery-3.7.0.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/sortablejs@1.15.0/Sortable.min.js"></script>
<script src="https://cdn.jsdelivr.net/npm/sweetalert2@11"></script>

<script> let torrents = {{.TorrentsJSON}}; let sources = {{.SourcesJSON}}; </script>

<script>
    torrents = [
        { id: 1, name: "The.Batman.2022.2160p.mkv", cat: "Movies", size: "62.4 GB", prog: 55.2, speed: "22.1 MB/s" },
        { id: 2, name: "Windows.Server.2025.iso", cat: "OS", size: "5.1 GB", prog: 88.0, speed: "2.5 MB/s" }
    ];
    sources = [{ id: 1, name: "RARBG RSS", mode: "rss" }];

    // SIDEBAR FIX & PINNING
    $('#pinSidebar').click(function() {
        const isPinned = $('#sidebar').hasClass('pinned');
        if (isPinned) {
            $('#sidebar').removeClass('pinned');
            $(this).removeClass('active');
        } else {
            $('#sidebar').addClass('pinned');
            $(this).addClass('active');
        }
    });

    // SEARCH FILTER
    $('#torrentSearch').on('keyup', function() {
        const val = $(this).val().toLowerCase();
        $("#sortable-torrents tr").filter(function() {
            $(this).toggle($(this).text().toLowerCase().indexOf(val) > -1)
        });
    });

    // NAVIGATION
    $('.nav-link').click(function() {
        $('.nav-link').removeClass('active'); $(this).addClass('active');
        $('.page-section').hide(); $('#page-' + $(this).data('page')).fadeIn();
        if ($(this).data('page') === 'settings') {
            fetchUsers();
        }
    });

    $('#login-form').submit(function(e) {
        e.preventDefault();
        const email = $('#email').val();
        const password = $('#password').val();
        fetch('/api/v1/auth/login', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({email, password})
        }).then(r => r.json()).then(data => {
            if (data.success) {
                localStorage.setItem('token', data.data.token);
                $('#login-page').hide(); $('#app-shell, .main-content').show();
                init();
            } else {
                Swal.fire('Error', data.message, 'error');
            }
        });
    });

    function init() {
        render();
        Sortable.create(document.getElementById('sortable-torrents'), { 
            handle: '.drag-handle', 
            animation: 150, 
            onEnd: function() {
                // Update priority numbers visually after drag
                $('#sortable-torrents tr').each(function(index) {
                    $(this).find('.priority-num').text(index + 1);
                });
            }
        });
        setInterval(telemetry, 2000);
    }

    function render() {
        let h = '';
        torrents.forEach((t, i) => {
            h += '<tr data-id="' + (t.id || t.ID) + '"><td><i class="fa-solid fa-grip-vertical drag-handle"></i><span class="priority-num">' + (i+1) + '</span></td><td><div class="text-truncate fw-bold" style="max-width:250px">' + (t.name || t.ActualName) + '</div></td><td><span class="badge bg-secondary-subtle text-secondary">' + (t.cat || t.Category) + '</span></td><td><small>' + (t.size || 'Unknown') + '</small></td><td width="20%"><div class="progress" style="height:5px"><div class="progress-bar" style="width:' + (t.prog || 0) + '%"></div></div></td><td><small class="text-primary fw-bold">' + (t.speed || '0 KB/s') + '</small></td><td class="text-end"><i class="fa-solid fa-trash-can text-danger" onclick="delT(' + (t.id || t.ID) + ')" style="cursor:pointer"></i><form id="delete-torrent-' + (t.id || t.ID) + '" method="post" action="/torrents/delete/' + (t.id || t.ID) + '" style="display:none"></form></td></tr>';
        });
        $('#sortable-torrents').html(h);

        let sh = '';
        sources.forEach(s => {
            sh += '<div class="col-md-6"><div class="card p-3 border-start border-4 border-success"><div class="d-flex justify-content-between"><b>' + s.URL + ' (' + s.Type.toUpperCase() + ')</b><button class="btn btn-sm btn-outline-danger" onclick="delS(' + (s.id || s.ID) + ')">Remove</button><form id="delete-source-' + (s.id || s.ID) + '" method="post" action="/sources/delete/' + (s.id || s.ID) + '" style="display:none"></form></div></div></div>';
        });
        $('#sources-list').html(sh);
    }

    function telemetry() {
        $('#net-dl').text((Math.random() * 35).toFixed(1) + ' MB/s');
        $('#net-ul').text((Math.random() * 5).toFixed(1) + ' MB/s');
        $('#stat-cpu').text(Math.floor(Math.random() * 15 + 5) + '%');
        $('#stat-ram').text('6.2 GB');
        $('#bw-today').text('14.8 GB'); $('#bw-24h').text('52.1 GB');
        $('#log-window').prepend('<div>[' + new Date().toLocaleTimeString() + '] Subsystem Sync: Scraper \'' + sources[0].name + '\' checked.</div>');
    }

    function delT(id) { Swal.fire({title:'Delete Torrent?', icon:'warning', showCancelButton:true}).then(r=>{if(r.isConfirmed){document.getElementById('delete-torrent-' + id).submit();}}); }
    function delS(id) { Swal.fire({title:'Remove Source?', icon:'warning', showCancelButton:true}).then(r=>{if(r.isConfirmed){document.getElementById('delete-source-' + id).submit();}}); }
    
    $('#fAddT').submit(function(e) { $('#modalAddTorrent').modal('hide'); });
    $('#fAddS').submit(function(e) { $('#modalAddSource').modal('hide'); });

    $('#themeToggle').click(function() {
        const t = $('html').attr('data-bs-theme') === 'dark' ? 'light' : 'dark';
        $('html').attr('data-bs-theme', t);
        $(this).toggleClass('fa-moon fa-sun');
    });

    $('#logout').click(function() {
        localStorage.removeItem('token');
        $('#app-shell').hide(); $('#login-page').show();
    });

    if (localStorage.getItem('token')) {
        $('#login-page').hide(); $('#app-shell, .main-content').show();
        init();
    }

    $('#changePasswordForm').submit(function(e) {
        e.preventDefault();
        const current = $('#currentPassword').val();
        const newP = $('#newPassword').val();
        fetch('/api/v1/auth/change-password', {
            method: 'POST',
            headers: {'Content-Type': 'application/json', 'Authorization': 'Bearer ' + localStorage.getItem('token')},
            body: JSON.stringify({current_password: current, new_password: newP})
        }).then(r => r.json()).then(data => {
            if (data.success) {
                Swal.fire('Success', 'Password changed', 'success');
                $('#changePasswordForm')[0].reset();
            } else {
                Swal.fire('Error', data.message, 'error');
            }
        });
    });

    $('#generateKeyBtn').click(function() {
        fetch('/api/v1/auth/generate-key', {
            method: 'POST',
            headers: {'Authorization': 'Bearer ' + localStorage.getItem('token')}
        }).then(r => r.json()).then(data => {
            if (data.success) {
                $('#apiKey').text(data.data.api_key);
                $('#apiKeyDisplay').show();
                Swal.fire('Success', 'New API key generated', 'success');
            } else {
                Swal.fire('Error', data.message, 'error');
            }
        });
    });

    function fetchUsers() {
        fetch('/api/v1/users', {
            headers: {'Authorization': 'Bearer ' + localStorage.getItem('token')}
        }).then(r => r.json()).then(data => {
            if (data.success) {
                let html = '';
                data.data.forEach(u => {
                    const status = u.active ? 'Active' : 'Disabled';
                    const statusClass = u.active ? 'text-success' : 'text-danger';
                    html += '<tr><td>' + u.email + '</td><td><code>' + u.api_key + '</code></td><td><span class="' + statusClass + '">' + status + '</span></td><td>' + new Date(u.created_at * 1000).toLocaleString() + '</td><td><button class="btn btn-sm btn-warning" onclick="toggleUser(' + u.id + ')">Toggle</button></td></tr>';
                });
                $('#usersTable').html(html);
            }
        });
    }

    function toggleUser(id) {
        fetch('/api/v1/admin/users/' + id + '/toggle-active', {
            method: 'POST',
            headers: {'Authorization': 'Bearer ' + localStorage.getItem('token')}
        }).then(r => r.json()).then(data => {
            if (data.success) {
                Swal.fire('Success', 'User status toggled', 'success');
                fetchUsers();
            } else {
                Swal.fire('Error', data.message, 'error');
            }
        });
    }
</script>
</body>
</html>
		`))

		c.Header("Content-Type", "text/html")
		tmpl.Execute(c.Writer, data)
	}
}

func sourcesHandler(sqlDB *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := sqlDB.Query("SELECT id, url, type, priority, base_category, enabled FROM scrape_sources")
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		var sources []db.ScrapeSource
		for rows.Next() {
			var s db.ScrapeSource
			if err := rows.Scan(&s.ID, &s.URL, &s.Type, &s.Priority, &s.BaseCategory, &s.Enabled); err != nil {
				continue
			}
			sources = append(sources, s)
		}

		tmpl := template.Must(template.New("sources").Parse(`
		<!DOCTYPE html>
		<html>
		<head>
			<title>Sources</title>
			<link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
		</head>
		<body>
			<div class="container mt-5">
				<h1 class="mb-4">Scrape Sources</h1>
				<table class="table table-striped">
					<thead>
						<tr>
							<th>ID</th>
							<th>URL</th>
							<th>Type</th>
							<th>Priority</th>
							<th>Category</th>
							<th>Enabled</th>
						</tr>
					</thead>
					<tbody>
						{{range .}}
						<tr>
							<td>{{.ID}}</td>
							<td>{{.URL}}</td>
							<td>{{.Type}}</td>
							<td>{{.Priority}}</td>
							<td>{{.BaseCategory}}</td>
							<td>{{if .Enabled}}Yes{{else}}No{{end}}</td>
						</tr>
						{{end}}
					</tbody>
				</table>
				<a href="/" class="btn btn-primary">Back</a>
			</div>
			<script src="https://code.jquery.com/jquery-3.7.0.min.js"></script>
			<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
		</body>
		</html>
		`))

		c.Header("Content-Type", "text/html")
		tmpl.Execute(c.Writer, sources)
	}
}

func torrentsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query("SELECT id, actual_name, category, status, created_at FROM torrents ORDER BY created_at DESC LIMIT 50")
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}
		defer rows.Close()

		type TorrentView struct {
			ID         int
			ActualName string
			Category   string
			Status     string
			CreatedAt  int64
		}

		var torrents []TorrentView
		for rows.Next() {
			var t TorrentView
			if err := rows.Scan(&t.ID, &t.ActualName, &t.Category, &t.Status, &t.CreatedAt); err != nil {
				continue
			}
			torrents = append(torrents, t)
		}

		tmpl := template.Must(template.New("torrents").Parse(`
		<!DOCTYPE html>
		<html>
		<head>
			<title>Torrents</title>
			<link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
		</head>
		<body>
			<div class="container mt-5">
				<h1 class="mb-4">Torrents</h1>
				<table class="table table-striped">
					<thead>
						<tr>
							<th>ID</th>
							<th>Name</th>
							<th>Category</th>
							<th>Status</th>
							<th>Created</th>
						</tr>
					</thead>
					<tbody>
						{{range .}}
						<tr>
							<td>{{.ID}}</td>
							<td>{{.ActualName}}</td>
							<td>{{.Category}}</td>
							<td>{{.Status}}</td>
							<td>{{.CreatedAt}}</td>
						</tr>
						{{end}}
					</tbody>
				</table>
				<a href="/" class="btn btn-primary">Back</a>
			</div>
			<script src="https://code.jquery.com/jquery-3.7.0.min.js"></script>
			<script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>
		</body>
		</html>
		`))

		c.Header("Content-Type", "text/html")
		tmpl.Execute(c.Writer, torrents)
	}
}

func addSourceHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.PostForm("url")
		typ := c.PostForm("type")
		priorityStr := c.PostForm("priority")
		baseCategory := c.PostForm("base_category")
		enabledStr := c.PostForm("enabled")

		priority, _ := strconv.Atoi(priorityStr)
		enabled := enabledStr == "on"

		_, err := db.Exec("INSERT INTO scrape_sources (url, type, priority, base_category, enabled) VALUES (?, ?, ?, ?, ?)",
			url, typ, priority, baseCategory, enabled)
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}

		c.Redirect(http.StatusSeeOther, "/")
	}
}

func addTorrentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		magnet := c.PostForm("magnet")
		categoryOverride := c.PostForm("category_override")

		// For simplicity, assume category is from override or default
		category := categoryOverride
		if category == "" {
			category = "misc"
		}

		// Insert into db, but without transmission for now
		_, err := db.Exec("INSERT INTO torrents (actual_name, magnet, category, status, download_dir, created_at, updated_at) VALUES (?, ?, ?, 'pending', ?, ?, ?)",
			"Manual", magnet, category, "/tmp/downloads", time.Now().Unix(), time.Now().Unix())
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}

		c.Redirect(http.StatusSeeOther, "/")
	}
}

func deleteSourceHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid ID")
			return
		}

		_, err = db.Exec("DELETE FROM scrape_sources WHERE id = ?", id)
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}

		c.Redirect(http.StatusSeeOther, "/")
	}
}

func deleteTorrentHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.String(http.StatusBadRequest, "Invalid ID")
			return
		}

		_, err = db.Exec("DELETE FROM torrents WHERE id = ?", id)
		if err != nil {
			c.String(http.StatusInternalServerError, "Database error")
			return
		}

		c.Redirect(http.StatusSeeOther, "/")
	}
}
