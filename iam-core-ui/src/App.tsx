import React, { useState, useEffect } from 'react';
import axios from 'axios';

type View = 'dashboard' | 'organizations' | 'users' | 'roles' | 'provisioning' | 'clients' | 'config' | 'login-sandbox';

const App = () => {
  const [currentView, setCurrentView] = useState<View>('dashboard');
  const [selectedOrgId, setSelectedOrgId] = useState<string>('');

  useEffect(() => {
    // Auto-pick code from URL after redirect
    const urlParams = new URLSearchParams(window.location.search);
    const urlCode = urlParams.get('code');
    if (urlCode) {
      setCurrentView('login-sandbox');
    }
  }, []);

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand-container">
          <div className="brand-icon">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
              <path d="M12 2L4 5V11C4 16.03 7.41 20.73 12 22C16.59 20.73 20 16.03 20 11V5L12 2Z" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
              <path d="M12 12V17" stroke="white" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"/>
              <circle cx="12" cy="9" r="2" stroke="white" strokeWidth="2"/>
            </svg>
          </div>
          <div className="brand-name">IDENTITY HUB</div>
        </div>

        <nav className="nav-group">
          <div className="nav-label">OVERVIEW</div>
          <NavItem 
            active={currentView === 'dashboard'} 
            onClick={() => setCurrentView('dashboard')}
            icon="📊"
            label="Dashboard"
          />
          
          <div className="nav-label">IDENTITY CONTROL</div>
          <NavItem 
            active={currentView === 'organizations'} 
            onClick={() => setCurrentView('organizations')}
            icon="🏢"
            label="Organizations"
          />
          <NavItem 
            active={currentView === 'users'} 
            onClick={() => setCurrentView('users')}
            icon="👤"
            label="User Directory"
          />
          <NavItem 
            active={currentView === 'roles'} 
            onClick={() => setCurrentView('roles')}
            icon="🛡️"
            label="Roles & Access"
          />
          
          <div className="nav-label">OPERATIONS</div>
          <NavItem 
            active={currentView === 'provisioning'} 
            onClick={() => setCurrentView('provisioning')}
            icon="🚀"
            label="Provisioning"
          />
          <NavItem 
            active={currentView === 'clients'} 
            onClick={() => { setCurrentView('clients'); setSelectedOrgId(''); }}
            icon="🔑"
            label="OIDC Clients"
          />

          <div className="nav-label">TESTING</div>
          <NavItem 
            active={currentView === 'login-sandbox'} 
            onClick={() => setCurrentView('login-sandbox')}
            icon="🧪"
            label={
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                Login Test
                <span style={{ fontSize: '0.6rem', padding: '2px 6px', background: 'var(--accent-rose)', borderRadius: '4px', color: 'white' }}>BETA</span>
              </div>
            }
          />
          
          <div className="nav-label">SYSTEM</div>
          <NavItem 
            active={currentView === 'config'} 
            onClick={() => setCurrentView('config')}
            icon="⚙️"
            label="Engine Config"
          />

        </nav>

        <div style={{ marginTop: 'auto' }}>
          <div className="glass-card stat-widget" style={{ padding: '1rem', borderRadius: '16px', background: 'rgba(99, 102, 241, 0.05)' }}>
            <div className="stat-label" style={{ fontSize: '0.7rem' }}>ENGINE STATUS</div>
            <div className="status-indicator" style={{ marginTop: '4px' }}>
              <div className="status-dot"></div>
              <span style={{ color: '#10b981' }}>OPERATIONAL</span>
            </div>
          </div>
        </div>
      </aside>

      <main className="main-viewport">
        <div className="animate-fade">
          {currentView === 'dashboard' && <DashboardView />}
          {currentView === 'organizations' && (
            <OrganizationView 
              onManage={(id: string) => {
                setSelectedOrgId(id);
                setCurrentView('clients');
              }} 
            />
          )}
          {currentView === 'users' && <IdentityView />}
          {currentView === 'roles' && <PlaceholderView title="Roles & Access" description="Define RBAC policies and permission scopes across realms." />}
          {currentView === 'provisioning' && <ProvisioningView />}
          {currentView === 'clients' && <ClientManagementView initialOrgId={selectedOrgId} />}
          {currentView === 'config' && <ConfigView />}
          {currentView === 'login-sandbox' && <LoginTestView />}
        </div>
      </main>
    </div>
  );
};

const NavItem = ({ active, onClick, icon, label }: any) => (
  <div className={`nav-item ${active ? 'active' : ''}`} onClick={onClick}>
    <span className="nav-icon">{icon}</span>
    <span>{label}</span>
  </div>
);

const DashboardView = () => {
  const [stats, setStats] = useState<any>(null);
  const [events, setEvents] = useState<any[]>([]);

  useEffect(() => {
    fetch('/api/v1/system/stats').then(res => res.json()).then(d => d.success && setStats(d.data));
    fetch('/api/v1/system/events').then(res => res.json()).then(d => d.success && setEvents(d.data || []));
  }, []);

  return (
    <>
      <header className="page-header">
        <div className="page-title">
          <h1>Control Plane Overview</h1>
          <p className="page-subtitle">Unified monitoring of all identity slices and auth traffic.</p>
        </div>
        <div className="glass-card" style={{ padding: '8px 16px', borderRadius: '12px', border: '1px solid #10b98133', background: '#10b98111' }}>
          <div className="status-indicator"><div className="status-dot"></div> <span style={{ color: '#10b981' }}>{stats?.healthStatus || 'SYSTEMS'} HEALTHY</span></div>
        </div>
      </header>

      <div className="stats-container">
        <div className="glass-card stat-widget">
          <div className="stat-label">HUB USERS</div>
          <div className="stat-value">{stats?.userCount ?? '...'}</div>
          <div className="stat-trend trend-up">↑ Real-time</div>
        </div>
        <div className="glass-card stat-widget">
          <div className="stat-label">TOTAL REALMS</div>
          <div className="stat-value">{stats?.orgCount ?? '...'}</div>
          <div className="stat-trend trend-up">Active Deployment</div>
        </div>
        <div className="glass-card stat-widget">
          <div className="stat-label">AUTH SUCCESS RATE</div>
          <div className="stat-value">{stats?.successRate ?? '99.98'}%</div>
          <div className="stat-trend trend-up">Peak Performance</div>
        </div>
      </div>

      <div className="dashboard-grid" style={{ gridTemplateColumns: '1.5fr 1fr' }}>
        <div className="glass-card">
          <h3 className="section-title">📉 Identity Growth</h3>
          <div style={{ height: '200px', display: 'flex', alignItems: 'flex-end', gap: '12px', padding: '20px 0' }}>
            {[40, 60, 45, 90, 65, 80, 100].map((h, i) => (
              <div key={i} style={{ flex: 1, background: 'linear-gradient(to top, var(--primary-glow), transparent)', height: `${h}%`, borderRadius: '4px 4px 0 0', opacity: 0.6 }}></div>
            ))}
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', color: 'var(--text-muted)', fontSize: '0.7rem' }}>
            <span>MON</span><span>TUE</span><span>WED</span><span>THU</span><span>FRI</span><span>SAT</span><span>SUN</span>
          </div>
        </div>
        <div className="glass-card">
          <h3 className="section-title">🔔 Recent Security Events</h3>
          <div className="form-section" style={{ gap: '12px' }}>
            {events.length === 0 ? (
              <div style={{ opacity: 0.5, textAlign: 'center', padding: '2rem' }}>Listening for events...</div>
            ) : (
              events.map((e, i) => (
                <div key={i} style={{ padding: '12px', background: 'rgba(255,255,255,0.02)', borderRadius: '12px', borderLeft: `3px solid ${e.severity === 'warn' ? 'var(--accent-rose)' : 'var(--primary-glow)'}` }}>
                  <div style={{ fontWeight: 700, fontSize: '0.85rem' }}>{e.title}</div>
                  <div style={{ fontSize: '0.75rem', opacity: 0.6 }}>{e.description}</div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </>
  );
};

const ProvisioningView = () => (
  <>
    <header className="page-header">
      <div className="page-title">
        <h1>Provisioning Pipeline</h1>
        <p className="page-subtitle">Track the lifecycle of identity realm deployments.</p>
      </div>
    </header>
    <div className="glass-card">
      <h2 className="section-title">🚀 Recent Tasks</h2>
      <div className="premium-table-container">
        <table className="premium-table">
          <thead>
            <tr>
              <th>Task ID</th>
              <th>Target Slice</th>
              <th>Type</th>
              <th>Status</th>
              <th>Duration</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td><span className="id-badge">TSK-9921</span></td>
              <td><strong>central-lab</strong></td>
              <td>CREATE_REALM</td>
              <td><span className="status-indicator" style={{color: '#10b981'}}><div className="status-dot"></div> COMPLETED</span></td>
              <td>12.4s</td>
            </tr>
            <tr>
              <td><span className="id-badge">TSK-9920</span></td>
              <td><strong>propass-auth</strong></td>
              <td>SETUP_HUB</td>
              <td><span className="status-indicator" style={{color: '#10b981'}}><div className="status-dot"></div> COMPLETED</span></td>
              <td>4.1s</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </>
);

const OrganizationView = ({ onManage }: { onManage: (id: string) => void }) => {
  const [orgs, setOrgs] = useState<any[]>([]);
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [enableSSO, setEnableSSO] = useState(false);
  const [hubRealm, setHubRealm] = useState('');
  const [defaultHub, setDefaultHub] = useState('');
  const [loading, setLoading] = useState(false);

  const fetchOrgs = () => {
    fetch('/api/v1/organizations')
      .then(res => res.json())
      .then(d => d.success && setOrgs(d.data || []));
  };

  const fetchConfig = () => {
    fetch('/api/v1/system/config')
      .then(res => res.json())
      .then(d => {
        if (d.success) {
          setDefaultHub(d.data.hubRealm);
          setHubRealm(d.data.hubRealm);
        }
      });
  };

  useEffect(() => {
    fetchOrgs();
    fetchConfig();
  }, []);

  const createOrg = async (e: any) => {
    e.preventDefault();
    setLoading(true);
    const res = await fetch('/api/v1/organizations', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ 
        id: slug, 
        displayName: name, 
        enableSSO,
        hubRealm: enableSSO ? hubRealm : "" 
      })
    });
    const d = await res.json();
    if (d.success) {
      setOrgs([...orgs, d.data]);
      setName(''); setSlug(''); setEnableSSO(false);
    } else {
      alert("Provisioning failed: " + (d.message || "Unknown error"));
    }
    setLoading(false);
  };

  return (
    <>
      <header className="page-header">
        <div className="page-title">
          <h1>Organization Control</h1>
          <p className="page-subtitle">Manage isolated identity realms and SSO brokering.</p>
        </div>
      </header>

      <div className="dashboard-grid">
        <div className="glass-card">
          <h2 className="section-title">📦 Active Deployments</h2>
          <div className="premium-table-container">
            <table className="premium-table">
              <thead>
                <tr>
                  <th>Identity Slice / ID</th>
                  <th>Display Name</th>
                  <th>SSO Hub</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {orgs.length === 0 ? (
                  <tr><td colSpan={4} style={{ textAlign: 'center', opacity: 0.5, padding: '3rem' }}>No active organizations found.</td></tr>
                ) : (
                  orgs.sort((a,b) => b.id.localeCompare(a.id)).map(o => (
                    <tr key={o.id}>
                      <td><span className="id-badge">{o.id}</span></td>
                      <td style={{ fontWeight: 700 }}>{o.displayName}</td>
                      <td>
                        {o.enableSSO ? 
                          <span style={{ color: 'var(--primary-glow)', fontWeight: 700, fontSize: '0.75rem' }}>
                            VIA {o.hubRealm.toUpperCase()}
                          </span> : 
                          <span style={{ opacity: 0.3 }}>DIRECT</span>
                        }
                      </td>
                      <td>
                        <button 
                          className="btn-premium" 
                          style={{ padding: '6px 12px', fontSize: '0.75rem', borderRadius: '8px' }}
                          onClick={() => onManage(o.id)}
                        >
                          Manage
                        </button>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </div>

        <div className="glass-card">
          <h2 className="section-title">⚡ Quick Provision</h2>
          <form className="form-section" onSubmit={createOrg}>
            <div className="form-group">
              <label>Organization Name</label>
              <input 
                className="modern-input" 
                placeholder="e.g. Acme Corporation" 
                value={name} 
                onChange={e => setName(e.target.value)}
                required
              />
            </div>
            <div className="form-group">
              <label>Unique ID (Slug)</label>
              <input 
                className="modern-input" 
                placeholder="acme-corp" 
                value={slug}
                onChange={e => setSlug(e.target.value)}
                required
              />
            </div>
            
            <label className="checkbox-group">
              <input 
                type="checkbox" 
                checked={enableSSO} 
                onChange={e => setEnableSSO(e.target.checked)} 
              />
              <div>
                <div style={{ fontWeight: 700, fontSize: '0.85rem' }}>Enable SSO Brokering</div>
                <div style={{ fontSize: '0.75rem', opacity: 0.6 }}>Federate login via a Hub Realm</div>
              </div>
            </label>

            {enableSSO && (
              <div className="animate-fade" style={{ background: 'rgba(255,255,255,0.02)', padding: '1rem', borderRadius: '12px', border: '1px solid var(--glass-border)' }}>
                <div className="form-group">
                  <label>Hub Realm (Identity Source)</label>
                  <div className="input-with-hint">
                    <input 
                      list="hub-realms"
                      className="modern-input" 
                      placeholder="Enter or select hub realm..."
                      value={hubRealm} 
                      onChange={e => setHubRealm(e.target.value)}
                      style={{ background: '#1a1d26' }}
                    />
                    <datalist id="hub-realms">
                      <option value={defaultHub}>System Default</option>
                      {orgs.filter(o => o.id !== slug).map(o => (
                        <option key={o.id} value={o.id}>{o.displayName}</option>
                      ))}
                    </datalist>
                    {orgs.length === 0 && (
                      <p style={{ fontSize: '0.7rem', color: 'var(--warning)', marginTop: '4px' }}>
                        ⚠️ No existing organizations found. Ensure the Hub exists in Keycloak.
                      </p>
                    )}
                  </div>
                </div>
              </div>
            )}

            <button className="btn-premium" disabled={loading} type="submit" style={{ marginTop: '1rem' }}>
              {loading ? 'Processing...' : 'Provision Realm'}
            </button>
          </form>
        </div>
      </div>
    </>
  );
};

const IdentityView = () => {
  const [users, setUsers] = useState<any[]>([]);
  const [orgs, setOrgs] = useState<any[]>([]);
  const [selectedRealm, setSelectedRealm] = useState('global');
  const [showModal, setShowModal] = useState(false);
  
  // Form fields
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [targetRealm, setTargetRealm] = useState('global'); // Realm to create user in
  const [loading, setLoading] = useState(false);

  const fetchUsers = (realm: string) => {
    fetch(`/api/v1/identities/${realm}`).then(res => res.json()).then(d => d.success && setUsers(d.data || []));
  };

  const fetchOrgs = () => {
    fetch('/api/v1/organizations').then(res => res.json()).then(d => d.success && setOrgs(d.data || []));
  };

  useEffect(() => {
    fetchUsers(selectedRealm);
    fetchOrgs();
  }, [selectedRealm]);

  const createUser = async (e: any) => {
    e.preventDefault();
    setLoading(true);
    const res = await fetch(`/api/v1/identities/${targetRealm}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, email, password })
    });
    const d = await res.json();
    if (d.success) {
      if (selectedRealm === targetRealm || selectedRealm === 'global') fetchUsers(selectedRealm);
      setShowModal(false);
      setUsername(''); setEmail(''); setPassword('');
    } else {
      alert("Registration failed: " + (d.message || "Unknown error"));
    }
    setLoading(false);
  };

  return (
    <>
      <header className="page-header">
        <div className="page-title">
          <h1>Identity Management</h1>
          <p className="page-subtitle">View and control global user identities across all realms.</p>
        </div>
        <div style={{ display: 'flex', gap: '12px' }}>
          <select 
            className="modern-input" 
            style={{ width: '200px', fontSize: '0.8rem' }}
            value={selectedRealm}
            onChange={(e) => setSelectedRealm(e.target.value)}
          >
            <option value="global">System Hub (Global)</option>
            {orgs.map(o => <option key={o.id} value={o.id}>{o.displayName}</option>)}
          </select>
          <button className="btn-premium" onClick={() => { setShowModal(true); setTargetRealm(selectedRealm); }}>+ New Identity</button>
        </div>
      </header>

      <div className="glass-card">
        <h2 className="section-title">👥 User Directory: {selectedRealm.toUpperCase()}</h2>
        <div className="premium-table-container">
          <table className="premium-table">
            <thead>
              <tr>
                <th>Username</th>
                <th>Email Address</th>
                <th>Role</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              {users.length === 0 ? (
                <tr><td colSpan={4} style={{ textAlign: 'center', opacity: 0.5, padding: '3rem' }}>No users found in this realm.</td></tr>
              ) : (
                users.map(u => (
                  <tr key={u.username}>
                    <td style={{ fontWeight: 700 }}>{u.username}</td>
                    <td>{u.email}</td>
                    <td><span className="id-badge" style={{ color: 'var(--secondary-glow)' }}>USER</span></td>
                    <td><span className="status-indicator" style={{color: '#10b981'}}><div className="status-dot"></div> ACTIVE</span></td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>

      {showModal && (
        <div style={{
          position: 'fixed',
          inset: 0,
          background: 'rgba(0,0,0,0.8)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          zIndex: 1000,
          backdropFilter: 'blur(8px)'
        }}>
          <div className="glass-card animate-fade" style={{ width: '450px', border: '1px solid var(--primary-glow)' }}>
            <h2 className="section-title">✨ Provision New Identity</h2>
            <form className="form-section" onSubmit={createUser}>
              <div className="form-group">
                <label>Target Realm / Organization</label>
                <select 
                  className="modern-input" 
                  value={targetRealm} 
                  onChange={e => setTargetRealm(e.target.value)}
                >
                  <option value="global">System Hub (Global)</option>
                  {orgs.map(o => <option key={o.id} value={o.id}>{o.displayName}</option>)}
                </select>
              </div>
              <div className="form-group">
                <label>Username</label>
                <input 
                  className="modern-input" 
                  value={username} 
                  onChange={e => setUsername(e.target.value)} 
                  required 
                  placeholder="e.g. johndoe"
                />
              </div>
              <div className="form-group">
                <label>Email Address</label>
                <input 
                  type="email"
                  className="modern-input" 
                  value={email} 
                  onChange={e => setEmail(e.target.value)} 
                  required 
                  placeholder="john@example.com"
                />
              </div>
              <div className="form-group">
                <label>Temporary Password</label>
                <input 
                  type="password"
                  className="modern-input" 
                  value={password} 
                  onChange={e => setPassword(e.target.value)} 
                  required 
                  placeholder="••••••••"
                />
              </div>
              <div style={{ display: 'flex', gap: '12px', marginTop: '1rem' }}>
                <button className="btn-premium" style={{ flex: 1 }} type="submit" disabled={loading}>
                  {loading ? 'Creating...' : 'Create Identity'}
                </button>
                <button 
                  className="btn-premium" 
                  style={{ background: 'rgba(255,255,255,0.05)', border: '1px solid rgba(255,255,255,0.1)' }} 
                  onClick={() => setShowModal(false)}
                  type="button"
                >
                  Cancel
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </>
  );
};

const ClientManagementView = ({ initialOrgId }: { initialOrgId?: string }) => {
  const [orgs, setOrgs] = useState<any[]>([]);
  const [selectedOrg, setSelectedOrg] = useState<string>(initialOrgId || '');
  const [clients, setClients] = useState<any[]>([]);
  const [secrets, setSecrets] = useState<Record<string, string>>({});
  const [loading, setLoading] = useState(false);
  const [editingClient, setEditingClient] = useState<any>(null);
  const [redirects, setRedirects] = useState('');

  const fetchOrgs = () => {
    fetch('/api/v1/organizations')
      .then(res => res.json())
      .then(d => d.success && setOrgs(d.data || []));
  };

  useEffect(() => {
    fetchOrgs();
  }, []);

  useEffect(() => {
    if (selectedOrg) {
      setLoading(true);
      fetch(`/api/v1/organizations/${selectedOrg}/clients`)
        .then(res => res.json())
        .then(d => {
          if (d.success) setClients(d.data || []);
          setLoading(false);
        });
    }
  }, [selectedOrg]);

  const toggleSecret = async (clientId: string) => {
    if (secrets[clientId]) {
      const newSecrets = { ...secrets };
      delete newSecrets[clientId];
      setSecrets(newSecrets);
      return;
    }
    const res = await fetch(`/api/v1/organizations/${selectedOrg}/clients/${clientId}/secret`);
    const d = await res.json();
    if (d.success) {
      setSecrets({ ...secrets, [clientId]: d.data.secret });
    }
  };

  const handleEdit = (client: any) => {
    setEditingClient(client);
    setRedirects(client.redirectURIs?.join(', ') || '');
  };

  const saveClient = async () => {
    const res = await fetch(`/api/v1/organizations/${selectedOrg}/clients/${editingClient.id}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        clientId: editingClient.clientId,
        public: editingClient.public,
        redirectURIs: redirects.split(',').map(s => s.trim())
      })
    });
    if (res.ok) {
        alert('Client updated successfully!');
        setEditingClient(null);
        fetch(`/api/v1/organizations/${selectedOrg}/clients`)
          .then(res => res.json())
          .then(d => d.success && setClients(d.data || []));
    }
  };

  return (
    <>
      <header className="page-header">
        <div className="page-title">
          <h1>Client Management</h1>
          <p className="page-subtitle">Configure OIDC applications and manage secrets across realms.</p>
        </div>
      </header>

      <div className="dashboard-grid">
        <div className="glass-card" style={{ gridColumn: 'span 2' }}>
          <h2 className="section-title">🏢 Identity Slice Selection</h2>
          <div className="form-group" style={{ maxWidth: '400px' }}>
             <select 
               className="modern-input" 
               value={selectedOrg} 
               onChange={e => setSelectedOrg(e.target.value)}
             >
               <option value="">-- Choose an Organization --</option>
               {orgs.map(o => <option key={o.id} value={o.id}>{o.displayName} ({o.id})</option>)}
             </select>
          </div>
        </div>

        {selectedOrg && (
          <div className="glass-card" style={{ gridColumn: 'span 2' }}>
            <h2 className="section-title">🔑 Registered OIDC Clients</h2>
            {loading ? <p>Loading clients...</p> : (
              <div className="premium-table-container">
                <table className="premium-table">
                  <thead>
                    <tr>
                      <th>Application Name / ID</th>
                      <th>Access Type</th>
                      <th>Endpoints</th>
                      <th>Security Secret</th>
                      <th>Operations</th>
                    </tr>
                  </thead>
                  <tbody>
                    {clients.filter(c => !c.clientId.includes('realm-management') && !c.clientId.includes('account') && !['admin-cli', 'broker', 'security-admin-console', 'master-realm'].includes(c.clientId)).length === 0 ? (
                      <tr><td colSpan={5} style={{ textAlign: 'center', opacity: 0.5, padding: '2rem' }}>No custom applications found in this realm.</td></tr>
                    ) : clients
                        .filter(c => !c.clientId.includes('realm-management') && !c.clientId.includes('account') && !['admin-cli', 'broker', 'security-admin-console', 'master-realm'].includes(c.clientId))
                        .map(c => (
                      <tr key={c.id}>
                        <td>
                          <div style={{ display: 'flex', flexDirection: 'column' }}>
                            <span style={{ fontWeight: 800, color: 'white', fontSize: '1rem', letterSpacing: '-0.02em' }}>{c.name || (c.clientId?.endsWith('-broker') ? `SSO Broker: ${c.clientId.replace('-broker', '')}` : c.clientId)}</span>
                            <span style={{ fontSize: '0.65rem', opacity: 0.5, fontFamily: 'monospace', marginTop: '2px' }}>SYSTEM ID: {c.clientId}</span>
                          </div>
                        </td>
                        <td>
                          <div className="id-badge" style={{ 
                            background: c.public ? 'rgba(255,255,255,0.05)' : 'rgba(99, 102, 241, 0.1)',
                            color: c.public ? '#94a3b8' : 'var(--primary-glow)',
                            border: `1px solid ${c.public ? 'rgba(255,255,255,0.1)' : 'var(--primary-glow)'}`
                          }}>
                            {c.public ? 'PUBLIC (PKCE)' : 'CONFIDENTIAL'}
                          </div>
                        </td>
                        <td>
                          <div style={{ maxWidth: '200px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', fontSize: '0.75rem', opacity: 0.8 }}>
                            {c.redirectURIs?.length > 0 ? (
                                <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
                                    {c.redirectURIs.slice(0, 2).map((uri: string) => <li key={uri} style={{ marginBottom: '2px' }}>{uri}</li>)}
                                    {c.redirectURIs.length > 2 && <li>+{c.redirectURIs.length - 2} more...</li>}
                                </ul>
                            ) : <span style={{ opacity: 0.3 }}>None configured</span>}
                          </div>
                        </td>
                        <td>
                          {!c.public ? (
                            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                               <input 
                                 type={secrets[c.id] ? "text" : "password"} 
                                 className="modern-input" 
                                 value={secrets[c.id] || "••••••••••••••••"} 
                                 readOnly 
                                 style={{ width: '140px', fontSize: '0.7rem', padding: '4px 8px', background: 'rgba(0,0,0,0.2)', border: '1px solid rgba(255,255,255,0.1)' }}
                               />
                               <button 
                                 className="btn-premium" 
                                 style={{ padding: '4px 8px', fontSize: '0.6rem', background: 'var(--primary-glow)' }}
                                 onClick={() => toggleSecret(c.id)}
                               >
                                 {secrets[c.id] ? "HIDE" : "SHOW"}
                               </button>
                            </div>
                          ) : <span style={{ opacity: 0.3, fontSize: '0.7rem' }}>SECURED VIA PKCE</span>}
                        </td>
                        <td>
                           <button 
                             className="btn-premium" 
                             style={{ padding: '6px 12px', fontSize: '0.7rem', borderRadius: '6px' }}
                             onClick={() => handleEdit(c)}
                           >
                             EDIT CONFIG
                           </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        )}

        {editingClient && (
           <div className="glass-card animate-fade" style={{ gridColumn: 'span 2', border: '1px solid var(--primary-glow)', background: 'rgba(99, 102, 241, 0.05)' }}>
             <h2 className="section-title">⚙️ Configure Application: {editingClient.clientId}</h2>
             <div className="form-section">
               <div className="form-group">
                 <label>Valid Redirect URIs</label>
                 <textarea 
                   className="modern-input" 
                   value={redirects} 
                   onChange={e => setRedirects(e.target.value)}
                   style={{ minHeight: '100px', paddingTop: '12px', fontFamily: 'monospace', fontSize: '0.9rem' }}
                   placeholder="Enter URIs separated by commas..."
                 />
                 <p style={{ opacity: 0.5, fontSize: '0.75rem', marginTop: '8px' }}>
                   Comma-separated list of allowed callback URLs. Use * for wildcards (development only).
                 </p>
               </div>
               <div style={{ display: 'flex', gap: '16px', marginTop: '1.5rem' }}>
                 <button className="btn-premium" onClick={saveClient}>SAVE CHANGES</button>
                 <button className="btn-premium" style={{ background: 'rgba(255,255,255,0.05)', border: '1px solid rgba(255,255,255,0.1)' }} onClick={() => setEditingClient(null)}>CANCEL</button>
               </div>
             </div>
           </div>
        )}
      </div>
    </>
  );
};

const ConfigView = () => (
  <>
    <header className="page-header">
      <div className="page-title">
        <h1>Engine Config</h1>
        <p className="page-subtitle">System-level configuration and connectivity status.</p>
      </div>
    </header>

    <div className="dashboard-grid" style={{ gridTemplateColumns: '1fr 1fr' }}>
      <div className="glass-card">
        <h3 className="section-title">⚙️ Core Infrastructure</h3>
        <div className="form-section">
          {[
            { l: 'Core Framework', v: 'v4.2.0-modular' },
            { l: 'Auth Provider', v: 'Keycloak OIDC v22' },
            { l: 'Persistence', v: 'PostgreSQL 15 Cluster' },
            { l: 'Event Bus', v: 'Internal Hooks' }
          ].map(item => (
            <div className="form-group" key={item.l}>
              <label>{item.l}</label>
              <input className="modern-input" value={item.v} readOnly style={{ opacity: 0.7 }} />
            </div>
          ))}
        </div>
      </div>
      <div className="glass-card">
        <h3 className="section-title">📡 Connectivity Matrix</h3>
        <div style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
          {[
            { n: 'Keycloak API', s: 'STABLE', c: '#10b981' },
            { n: 'Primary DB', s: 'CONNECTED', c: '#10b981' },
            { n: 'SSO Hub', s: 'REACHABLE', c: '#10b981' },
            { n: 'Audit Service', s: 'IDLE', c: '#6366f1' }
          ].map(svc => (
            <div key={svc.n} className="glass-card" style={{ padding: '12px 20px', display: 'flex', justifyContent: 'space-between', alignItems: 'center', borderRadius: '12px' }}>
              <span style={{ fontWeight: 700 }}>{svc.n}</span>
              <span className="status-indicator" style={{ color: svc.c }}>
                <div className="status-dot" style={{ background: svc.c, boxShadow: `0 0 10px ${svc.c}` }}></div>
                {svc.s}
              </span>
            </div>
          ))}
        </div>
      </div>
    </div>
  </>
);

const PlaceholderView = ({ title, description }: any) => (
  <>
    <header className="page-header">
      <div className="page-title">
        <h1>{title}</h1>
        <p className="page-subtitle">{description}</p>
      </div>
    </header>
    <div className="glass-card" style={{ textAlign: 'center', padding: '10rem 2rem' }}>
      <div style={{ fontSize: '4rem', marginBottom: '2rem' }}>💎</div>
      <h2 style={{ fontSize: '2rem', marginBottom: '1rem' }}>Module in Beta</h2>
      <p style={{ color: 'var(--text-secondary)', maxWidth: '500px', margin: '0 auto' }}>
        Identity Pipeline functions for this module are currently being optimized for high-throughput environments.
      </p>
    </div>
  </>
);

const LoginTestView = () => {
  const [orgs, setOrgs] = useState<any[]>([]);
  const [method, setMethod] = useState<'password' | 'oauth' | 'otp'>('password');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<any>(null);
  
  // Auth Form Fields
  const [realm, setRealm] = useState('');
  const [clientId, setClientId] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [email, setEmail] = useState('');
  const [otpCode, setOtpCode] = useState('');
  const [code, setCode] = useState('');
  const [clientSecret, setClientSecret] = useState('');
  const [redirectUri, setRedirectUri] = useState(window.location.origin);
  const [codeVerifier, setCodeVerifier] = useState('');

  useEffect(() => {
    // Auto-pick code from URL after redirect
    const urlParams = new URLSearchParams(window.location.search);
    const urlCode = urlParams.get('code');
    if (urlCode) {
      setMethod('oauth');
      setCode(urlCode);
      
      // Recover context
      const savedVerifier = localStorage.getItem('pkce_verifier');
      if (savedVerifier) setCodeVerifier(savedVerifier);

      const savedRealm = localStorage.getItem('pkce_realm');
      if (savedRealm) setRealm(savedRealm);

      const savedClientId = localStorage.getItem('pkce_client_id');
      if (savedClientId) setClientId(savedClientId);

      // Clean up URL parameters immediately to prevent double fires
      window.history.replaceState({}, document.title, window.location.pathname);
      
      // We no longer rely on setTimeout to click a button to prevent race conditions.
      // The user can just click "Complete Authentication" so we avoid double requests.
    }
  }, []);

  useEffect(() => {
    fetch('/api/v1/organizations')
      .then(res => res.json())
      .then(d => {
        if (d.success) {
          setOrgs(d.data || []);
          // Only set defaults if we are NOT returning from an OIDC redirect
          const hasCode = new URLSearchParams(window.location.search).has('code');
          if (d.data?.length > 0 && !hasCode) {
            const first = d.data[0].id;
            setRealm(first);
            setClientId(first + "-app");
          }
        }
      });
  }, []);

  const requestOTP = async () => {
    setLoading(true);
    const res = await fetch('/api/v1/auth/otp/request', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, realm })
    });
    const d = await res.json();
    alert(d.success ? "OTP sent to " + email : "Error: " + d.message);
    setLoading(false);
  };

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setResult(null);

    const payload: any = { realm, clientId };
    if (method === 'password') { payload.username = username; payload.password = password; }
    if (method === 'otp') { payload.email = email; payload.otpCode = otpCode; }
    if (method === 'oauth') { 
      payload.code = code; 
      payload.redirectUri = redirectUri;
      if (codeVerifier) payload.codeVerifier = codeVerifier;
      if (clientSecret) payload.clientSecret = clientSecret;
    }

    try {
      const res = await fetch(`/api/v1/auth/token?method=${method}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
        credentials: 'include' // Important for cookie access
      });
      const d = await res.json();
      setResult(d);
    } catch (err: any) {
      setResult({ success: false, message: err.message });
    }
    setLoading(false);
  };

  return (
    <>
      <header className="page-header">
        <div className="page-title">
          <h1>Login Sandbox</h1>
          <p className="page-subtitle">Test multi-strategy authentication across different realms.</p>
        </div>
      </header>

      <div className="dashboard-grid" style={{ gridTemplateColumns: '1.2fr 1fr' }}>
        <div className="glass-card">
          <div style={{ display: 'flex', gap: '8px', marginBottom: '2rem', background: 'rgba(0,0,0,0.2)', padding: '6px', borderRadius: '14px', width: 'fit-content' }}>
            {(['password', 'oauth', 'otp'] as const).map(m => (
              <button 
                key={m}
                onClick={() => setMethod(m)}
                style={{ 
                  padding: '8px 20px', 
                  borderRadius: '10px', 
                  border: 'none',
                  fontSize: '0.85rem',
                  fontWeight: 700,
                  cursor: 'pointer',
                  background: method === m ? 'var(--primary-glow)' : 'transparent',
                  color: method === m ? 'white' : 'var(--text-muted)',
                  transition: 'all 0.2s'
                }}
              >
                {m.toUpperCase()}
              </button>
            ))}
          </div>

          <form className="form-section" onSubmit={handleLogin}>
            <div className="dashboard-grid" style={{ gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
              <div className="form-group">
                <label>Target Realm</label>
                <select className="modern-input" value={realm} onChange={e => setRealm(e.target.value)}>
                  {orgs.map(o => <option key={o.id} value={o.id}>{o.displayName}</option>)}
                </select>
              </div>
              <div className="form-group">
                <label>Client ID</label>
                <input 
                  className="modern-input" 
                  placeholder="e.g. portal-web" 
                  value={clientId} 
                  onChange={e => setClientId(e.target.value)} 
                  required 
                />
                <p style={{ fontSize: '0.65rem', opacity: 0.5, marginTop: '4px' }}>
                  Standard app clients use <code>{realm}-app</code>
                </p>
              </div>
            </div>

            {method === 'password' && (
              <div className="animate-fade" style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
                <div className="form-group">
                  <label>Username</label>
                  <input className="modern-input" value={username} onChange={e => setUsername(e.target.value)} required />
                </div>
                <div className="form-group">
                  <label>Password</label>
                  <input className="modern-input" type="password" value={password} onChange={e => setPassword(e.target.value)} required />
                </div>
              </div>
            )}

            {method === 'otp' && (
              <div className="animate-fade" style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
                <div className="form-group">
                  <label>Email Address</label>
                  <div style={{ display: 'flex', gap: '8px' }}>
                    <input className="modern-input" type="email" value={email} onChange={e => setEmail(e.target.value)} required />
                    <button type="button" className="btn-premium" style={{ whiteSpace: 'nowrap', padding: '0 1rem' }} onClick={requestOTP}>Get Code</button>
                  </div>
                </div>
                <div className="form-group">
                  <label>6-Digit Code</label>
                  <input className="modern-input" placeholder="000000" value={otpCode} onChange={e => setOtpCode(e.target.value)} required />
                </div>
              </div>
            )}

            {method === 'oauth' && (
              <div className="animate-fade" style={{ display: 'flex', flexDirection: 'column', gap: '1.5rem' }}>
                <div style={{ textAlign: 'center', padding: '1.5rem', background: 'rgba(255,255,255,0.02)', borderRadius: '20px', border: '1px solid rgba(255,255,255,0.05)' }}>
                  <h3 style={{ margin: '0 0 0.5rem 0', fontSize: '1rem' }}>Corporate Identity</h3>
                  <p style={{ margin: '0 0 1.5rem 0', fontSize: '0.75rem', opacity: 0.5 }}>Authentication is handled by your organization's SSO provider.</p>
                  
                  <button 
                    type="button"
                    className="btn-premium w-full"
                    style={{ 
                      padding: '1.25rem',
                      fontSize: '1rem',
                      background: 'linear-gradient(135deg, #6366f1 0%, #a855f7 100%)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      gap: '12px'
                    }}
                    onClick={async () => {
                      // FE is now "Dumb": Just tell BE what realm/client we want. 
                      // BE handles all security (PKCE generation & storage in HttpOnly cookie).
                      localStorage.setItem('pkce_realm', realm);
                      localStorage.setItem('pkce_client_id', clientId);

                      try {
                        const apiUrl = (import.meta as any).env?.VITE_API_URL || '/api/v1';
                        const res = await axios.get(`${apiUrl}/auth/authorize`, {
                          params: {
                            realm,
                            clientId,
                            redirectUri,
                            idpHint: 'corporate-idp'
                          },
                          withCredentials: true // Crucial to allow BE to set HttpOnly cookies
                        });
                        if (res.data.success && res.data.data.url) {
                          window.location.href = res.data.data.url;
                        }
                      } catch (err) {
                        console.error('Failed to get auth URL:', err);
                        alert('Could not initiate SSO session');
                      }
                    }}
                  >
                    <span>🛡️</span>
                    Continue with Propass Auth
                  </button>
                </div>

                <details style={{ opacity: 0.6 }}>
                  <summary style={{ fontSize: '0.7rem', cursor: 'pointer', textAlign: 'center', listStyle: 'none' }}>
                    ⚙️ Advanced OIDC Parameters
                  </summary>
                  <div style={{ marginTop: '1rem', display: 'flex', flexDirection: 'column', gap: '1rem', padding: '1rem', background: 'rgba(0,0,0,0.2)', borderRadius: '12px' }}>
                    <div className="form-group">
                      <label>Auth Code</label>
                      <input className="modern-input" value={code} onChange={e => setCode(e.target.value)} />
                    </div>
                    <div className="form-group">
                      <label>Redirect URI</label>
                      <input className="modern-input" value={redirectUri} onChange={e => setRedirectUri(e.target.value)} />
                    </div>
                    <button 
                      type="button"
                      className="btn-premium" 
                      style={{ fontSize: '0.75rem', opacity: 0.8 }}
                      onClick={async () => {
                        const array = new Uint8Array(32);
                        window.crypto.getRandomValues(array);
                        const verifier = btoa(String.fromCharCode(...array))
                          .replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
                        localStorage.setItem('pkce_verifier', verifier);
                        localStorage.setItem('pkce_realm', realm);
                        localStorage.setItem('pkce_client_id', clientId);
                        const msgBuffer = new TextEncoder().encode(verifier);
                        const hashBuffer = await crypto.subtle.digest('SHA-256', msgBuffer);
                        const challenge = btoa(String.fromCharCode(...new Uint8Array(hashBuffer)))
                          .replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
                        const authUrl = `http://localhost:8080/realms/${realm}/protocol/openid-connect/auth?client_id=${clientId}&redirect_uri=${encodeURIComponent(redirectUri)}&response_type=code&scope=openid&code_challenge=${challenge}&code_challenge_method=S256`;
                        window.location.href = authUrl;
                      }}
                    >
                      🚀 Manual OIDC Redirect
                    </button>
                  </div>
                </details>
              </div>
            )}

            <button 
              id="auto-auth-trigger"
              className="btn-premium" 
              type="submit" 
              disabled={loading} 
              style={{ 
                marginTop: '1rem', 
                width: '100%',
                background: code ? 'var(--accent-cyan)' : 'var(--primary-glow)',
                boxShadow: code ? '0 0 20px var(--accent-cyan)' : 'none'
              }}
            >
              {loading ? (
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: '8px' }}>
                  <div className="status-dot animate-pulse"></div>
                  {code ? 'Finalizing SSO Session...' : 'Authenticating...'}
                </div>
              ) : (
                code ? '✅ Complete Authentication' : `Login with ${method}`
              )}
            </button>
          </form>
        </div>

        <div className="glass-card">
          <h3 className="section-title">📡 Auth Result</h3>
          {result ? (
            <div className="animate-fade">
              <div className={`badge ${result.success ? 'badge-success' : 'badge-danger'}`} style={{ 
                marginBottom: '1rem', 
                background: result.success ? 'rgba(16, 185, 129, 0.1)' : 'rgba(244, 63, 94, 0.1)',
                color: result.success ? '#10b981' : '#f43f5e',
                border: `1px solid ${result.success ? '#10b98133' : '#f43f5e33'}`
              }}>
                {result.success ? 'SUCCESS' : 'FAILED'}
              </div>
              <pre className="modern-input" style={{ 
                height: '350px', 
                overflow: 'auto', 
                fontSize: '0.75rem', 
                whiteSpace: 'pre-wrap', 
                wordBreak: 'break-all',
                background: 'rgba(0,0,0,0.3)',
                fontFamily: 'var(--font-mono)'
              }}>
                {JSON.stringify(result, null, 2)}
              </pre>
              {result.success && result.data?.access_token && (
                <div style={{ marginTop: '1rem' }}>
                   <p style={{ fontSize: '0.7rem', color: 'var(--text-muted)', marginBottom: '4px' }}>PARSED SUBJECT (SUB):</p>
                   <code style={{ fontSize: '0.8rem', color: 'var(--accent-cyan)' }}>
                      {atob(result.data.access_token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')).substring(0, 100)}...
                   </code>
                </div>
              )}
            </div>
          ) : (
            <div style={{ opacity: 0.3, textAlign: 'center', padding: '5rem 0' }}>
              <div style={{ fontSize: '3rem', marginBottom: '1rem' }}>🗝️</div>
              <p>Execute a login strategy to see the OIDC response here.</p>
            </div>
          )}
        </div>
      </div>
    </>
  );
};

export default App;
