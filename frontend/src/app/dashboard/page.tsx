'use client';

import React, { useEffect, useState } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { api } from '../../lib/api';
import { useRouter } from 'next/navigation';
import { User } from '@/lib/types';

export default function DashboardPage() {
  const [profileData, setProfileData] = useState<any>(null);
  const [sessions, setSessions] = useState<any[]>([]);
  const [error, setError] = useState('');

  // MFA Enrollment View State Handles
  const [showMfaSetup, setShowMfaSetup] = useState(false);
  const [qrCodeUrl, setQrCodeUrl] = useState('');
  const [secretKey, setSecretKey] = useState('');
  const [otpCode, setOtpCode] = useState('');
  const [mfaSuccessMsg, setMfaSuccessMsg] = useState('');

  // Emergency Recovery / API Key One-Time Modal State Handles
  const [generatedRecoveryCodes, setGeneratedRecoveryCodes] = useState<string[]>([]);
  const [showCodesModal, setShowCodesModal] = useState(false);
  const [modalTitle, setModalTitle] = useState('🔒 Secure Recovery Backup Tokens');
  const [modalDescription, setModalDescription] = useState('Save these codes immediately in a safe password wrapper. They will never be displayed again.');
  const [isApiKeyView, setIsApiKeyView] = useState(false);

  // 🏢 B2B Multi-Tenant Real-Time Key Inventory Handles
  const [activeKeys, setActiveKeys] = useState<any[]>([]);
  const [lookupProjectId, setLookupProjectId] = useState('');

  // Account Settings Form State Handles
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [passwordLoading, setPasswordLoading] = useState(false);

  // Workspace Context State
  const [orgs, setOrgs] = useState<any[]>([]);
  const [activeOrgId, setActiveOrgId] = useState('');
  const [activeRole, setActiveRole] = useState('');

  // B2B Team Invitation State
  const [pendingInvites, setPendingInvites] = useState<any[]>([]);
  const [inviteEmail, setInviteEmail] = useState('');
  const [inviteRole, setInviteRole] = useState('member');
  const [testAcceptToken, setTestAcceptToken] = useState('');

  const router = useRouter();

  
  // --- NATIVE AUTHENTICATION FLOW ---
  // The component immediately attempts to fetch data.
  // If the user is unauthenticated, the api.ts Axios interceptor will automatically
  // catch the 401 error and redirect them back to the /login page.
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);


  async function fetchSecureProfile() {
    try {
      const res = await api.get('/users/me');
      setProfileData(res.data);
    } catch (err: any) {
      setError('Failed to load protected session information matrix.');
    }
  }

  const fetchActiveSessions = async () => {
    try {
      const res = await api.get('/auth/sessions');
      setSessions(res.data);
    } catch (err) {
      console.error("Failed to load active tracking records:", err);
    }
  };

  // 🔑 Query All Non-Revoked API Credentials for a Target Project Container
  const fetchProjectKeys = async (projId: string) => {
    if (!projId) return;
    try {
      const res = await api.get(`/workspaces/projects/${projId}/keys`);
      setActiveKeys(res.data);
    } catch (err) {
      console.error("Failed to sync project credentials table:", err);
    }
  };

  const fetchWorkspaces = async () => {
    try {
      const res = await api.get('/workspaces/my-orgs');
      setOrgs(res.data.organizations || []);
      setActiveOrgId(res.data.active_org_id || '');

      if (res.data.active_org_id && res.data.organizations) {
        const activeOrg = res.data.organizations.find((o: any) => o.id === res.data.active_org_id);
        if (activeOrg) setActiveRole(activeOrg.role);

        // 🎯 NEW: Fetch pending invites for this active workspace
        fetchPendingInvites();
      }
    } catch (err) {
      console.error("Failed to load workspace contexts");
    }
  };

  const fetchPendingInvites = async () => {
    try {
      const res = await api.get('/workspaces/invites');
      setPendingInvites(res.data || []);
    } catch (err) { console.error("Failed to fetch invites"); }
  };

  // 🛑 Revoke a Target Programmatic Secret Token Instantly
  const handleRevokeApiKey = async (keyId: string) => {
    const confirmRevoke = window.confirm("⚠️ Are you absolutely sure you want to revoke this credentials token? Connected B2B system actions using this string token will fail instantly.");
    if (!confirmRevoke) return;

    try {
      const res = await api.post(`/workspaces/keys/${keyId}/revoke`);
      if (res.status === 200) {
        alert("🔒 API Token revoked successfully.");
        // Hot refresh the localized key inventory table layout
        fetchProjectKeys(lookupProjectId);
      }
    } catch (err) {
      alert("Failed to execute key termination routine.");
    }
  };

  const handleRevokeSession = async (sessionId: string) => {
    try {
      const res = await api.post('/auth/sessions/revoke', { session_id: sessionId });
      if (res.status === 200) {
        fetchActiveSessions();
      }
    } catch (err) {
      alert('Failed to revoke targeted device session.');
    }
  };

  const handleInitiateMfaSetup = async () => {
    if (secretKey && qrCodeUrl) {
      setShowMfaSetup(true);
      return;
    }
    try {
      const res = await api.post('/auth/mfa/setup');
      if (res.status === 200) {
        setSecretKey(res.data.secret);
        setQrCodeUrl(res.data.qr_code_url);
        setShowMfaSetup(true);
      }
    } catch (err) {
      setError('Failed to initialize MFA cryptographic variables.');
    }
  };

  const handleVerifyAndActivateMfa = async () => {
    try {
      const res = await api.post('/auth/mfa/verify', { code: otpCode });
      if (res.status === 200) {
        setMfaSuccessMsg('🏆 Multi-Factor Security Activated Successfully!');
        setShowMfaSetup(false);
        setOtpCode('');
        setSecretKey('');
        setQrCodeUrl('');

        if (res.data.recovery_codes) {
          setModalTitle('🔒 Secure Recovery Backup Tokens');
          setModalDescription('Save these codes immediately in a safe password wrapper. They will never be displayed again.');
          setIsApiKeyView(false);
          setGeneratedRecoveryCodes(res.data.recovery_codes);
          setShowCodesModal(true);
        }
        fetchSecureProfile();
      }
    } catch (err: any) {
      alert(err.response?.data?.error || 'Verification failed. Please try the next rolling code.');
    }
  };

  const handlePasswordUpdateSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (passwordLoading) return;

    setPasswordLoading(true);
    try {
      const res = await api.post('/auth/settings/password', {
        current_password: currentPassword,
        new_password: newPassword,
      });
      if (res.status === 200) {
        alert('🎯 Test 4A Passed: Profile password rotated successfully within Zitadel Core!');
        setCurrentPassword('');
        setNewPassword('');
      }
    } catch (err: any) {
      alert(err.response?.data?.error || 'Password rotation handler failed.');
    } finally {
      setPasswordLoading(false);
    }
  };

  const handleDisableMfaClick = async () => {
    const passwordConfirm = prompt('Please enter your account password to confirm MFA deactivation:');
    if (!passwordConfirm) return;

    try {
      const res = await api.post('/auth/settings/mfa/disable', { password: passwordConfirm });
      if (res.status === 200) {
        alert('🎯 Test 4B Passed: Multi-Factor Authentication disabled successfully on both PostgreSQL and Zitadel!');
        window.location.reload();
      }
    } catch (err: any) {
      alert(err.response?.data?.error || 'Failed to remove security locks.');
    }
  };

  const handleContextSwitch = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    const targetId = e.target.value;
    if (!targetId) return;

    try {
      await api.post('/workspaces/switch', { target_org_id: targetId });
      // Reload the page to sync all table data to the new context
      window.location.reload();
    } catch (err) {
      alert("Failed to switch workspace context.");
    }
  };

  const initDashboard = async () => {
    try {
      const res = await api.get('/users/me');
      const userData = res.data.authenticated_ctx as User;
      
      setUser(userData); 
      setProfileData(res.data);
      
      // ✅ RBAC Frontend Route Protection
      if (userData && userData.role !== 'admin') {
        router.push('/dashboard/unauthorized');
        return; // Stop execution after redirect
      }

      await fetchWorkspaces();
      await fetchActiveSessions();
      
      setLoading(false); // Only set loading to false if we stay on this page
    } catch (err) {
      console.error("Failed to load dashboard", err);
      setLoading(false); // Ensure loading stops even on error
      // If unauthorized, the interceptor might redirect, but let's be safe:
      router.push('/login'); 
    }
  };

  useEffect(() => {
    initDashboard();
  }, []);

  if (loading) {
    return <div>Decoding Security Claims...</div>;
  }

  // Native Loading Guard
  if (error) return <div className="text-center p-20 text-red-500">{error}</div>;
  if (!profileData) return <div className="min-h-screen bg-gray-900 flex items-center justify-center text-indigo-400 font-bold">Decoding Security Claims...</div>;

  return (
    <div className="min-h-screen bg-gray-900 text-white p-10 select-none">
      <div className="max-w-4xl mx-auto space-y-6">

        {/* Dynamic Tenant Context Header Container */}
        <div className="flex flex-col md:flex-row justify-between items-start md:items-center bg-gray-800 p-6 rounded-xl border border-gray-700 gap-4">
          <div>
            <h1 className="text-2xl font-bold text-indigo-400">Secure Core Dashboard</h1>
            <div className="flex items-center gap-2 mt-1 text-sm text-gray-400">
              <span>Status: Authenticated Context</span>
              {activeRole && (
                <span className={`px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wider ${
                  activeRole === 'owner' ? 'bg-amber-500/20 text-amber-400 border border-amber-500/30' :
                  activeRole === 'admin' ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30' :
                  'bg-blue-500/20 text-blue-400 border border-blue-500/30'
                }`}>
                  {activeRole}
                </span>
              )}
            </div>
          </div>

          <div className="flex items-center gap-4 w-full md:w-auto">
            <div className="flex-1 md:w-64">
              <select
                value={activeOrgId}
                onChange={handleContextSwitch}
                className="w-full p-2 bg-gray-900 border border-gray-600 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500 font-semibold cursor-pointer appearance-none"
              >
                <option value="" disabled>Select Workspace Context...</option>
                {orgs.map((org) => (
                  <option key={org.id} value={org.id}>
                    🏢 {org.name}
                  </option>
                ))}
              </select>
            </div>
            <button
              onClick={async () => {
                try {
                  await api.post('/auth/logout');
                  localStorage.removeItem('access_token'); // Clear native token
                  window.location.href = '/login';
                } catch (err) {
                  console.error("Logout failed:", err);
                  alert("Failed to securely disconnect session.");
                }
              }}
              className="px-4 py-2 bg-red-900/40 hover:bg-red-800/60 border border-red-700/50 text-red-300 font-bold rounded-lg text-xs transition"
            >
              Disconnect
            </button>
          </div>
        </div>

        {/* Only render this if the user is an admin */}
        {user?.role === 'admin' && (
          <button
            onClick={async () => {
              try {
                const res = await api.get('/workspaces/rbac-test');
                alert("Success: " + JSON.stringify(res.data, null, 2));
              } catch (err: any) {
                // This will now only happen if an admin hits a route specifically designed for 'super-admin'
                alert("RBAC Blocked: " + (err.response?.data?.error || "Unknown error"));
              }
            }}
            className="px-4 py-2 bg-indigo-950/40 hover:bg-indigo-600 border border-indigo-500/30 text-indigo-400 hover:text-white rounded-lg font-bold text-sm transition"
          >
            Test RBAC Engine
          </button>
        )}

        {/* Identity Matrix Grid */}
        <div className="bg-gray-800 p-8 rounded-xl border border-gray-700 space-y-4">
          <h2 className="text-xl font-bold border-b border-gray-700 pb-2 text-gray-200">Identity Context Matrix</h2>
          <p className="text-lg">
            Welcome Back:{' '}
            <span className="text-emerald-400 font-semibold">{profileData.authenticated_ctx.email}</span>
          </p>
          <p className="text-sm text-gray-400">
            User Subject ID:{' '}
            <code className="bg-gray-900 p-1 rounded text-indigo-300">{profileData.authenticated_ctx.user_id}</code>
          </p>

          {mfaSuccessMsg && (
            <div className="p-3 bg-emerald-500/20 text-emerald-400 border border-emerald-500/50 rounded-lg text-sm font-semibold">
              {mfaSuccessMsg}
            </div>
          )}

          {!showMfaSetup && (
            <button
              onClick={handleInitiateMfaSetup}
              className="mt-4 px-5 py-2.5 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-sm tracking-wide transition"
            >
              Set Up Multi-Factor Auth (MFA)
            </button>
          )}
        </div>

        {/* Active Device Sessions Tracker Container */}
        <div className="bg-gray-800 p-8 rounded-xl border border-gray-700 space-y-4">
          <h2 className="text-xl font-bold border-b border-gray-700 pb-2 text-gray-200">Active Device Sessions</h2>
          <p className="text-sm text-gray-400">Monitor and remotely terminate active connection handles assigned to your profile state.</p>

          <div className="space-y-3 pt-2">
            {sessions.map((sess) => (
              <div key={sess.id} className="flex justify-between items-center bg-gray-900/60 p-4 rounded-xl border border-gray-700/50 hover:border-gray-600/50 transition">
                <div className="space-y-1 max-w-[80%]">
                  <p className="text-sm font-mono text-indigo-300 font-semibold truncate">{sess.user_agent}</p>
                  <div className="flex items-center gap-4 text-xs text-gray-400">
                    <span>IP: <code className="bg-gray-800 px-1 rounded text-emerald-400">{sess.ip_address}</code></span>
                    <span>•</span>
                    <span>Authenticated: {sess.created_at}</span>
                  </div>
                </div>
                <button
                  onClick={() => handleRevokeSession(sess.id)}
                  className="px-3 py-1.5 bg-red-950/40 hover:bg-red-600 text-red-400 hover:text-white rounded-lg border border-red-500/30 text-xs font-bold transition"
                >
                  Revoke Device
                </button>
              </div>
            ))}
            {sessions.length === 0 && (
              <p className="text-center py-4 text-sm text-gray-500">Querying active connection maps...</p>
            )}
          </div>
        </div>

        {/* Account Security Settings Card Container */}
        <div className="bg-gray-800 p-8 rounded-xl border border-gray-700 space-y-6">
          <h2 className="text-xl font-bold border-b border-gray-700 pb-2 text-gray-200">Account Security Settings</h2>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {/* Password Update Form */}
            <form onSubmit={handlePasswordUpdateSubmit} className="bg-gray-900/40 p-5 rounded-xl border border-gray-700/40 space-y-3">
              <h3 className="text-sm font-semibold text-indigo-300">Change Profile Password</h3>
              <input
                type="password"
                placeholder="Current Password"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
                className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500"
                required
              />
              <input
                type="password"
                placeholder="New Password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500"
                required
              />
              <button
                type="submit"
                disabled={passwordLoading}
                className="w-full py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-xs transition disabled:opacity-50"
              >
                {passwordLoading ? 'Rotating Credentials...' : 'Update Security Password'}
              </button>
            </form>

            {/* MFA Status Card */}
            <div className="bg-gray-900/40 p-5 rounded-xl border border-gray-700/40 flex flex-col justify-between">
              <div className="space-y-1">
                <h3 className="text-sm font-semibold text-indigo-300">Multi-Factor Authentication Status</h3>
                <p className="text-xs text-gray-400">Current Protection Status:
                  <span className="ml-1 text-emerald-400 font-bold font-mono">ACTIVE (TOTP)</span>
                </p>
              </div>

              <button
                onClick={handleDisableMfaClick}
                className="w-full mt-4 py-2 bg-red-950/40 hover:bg-red-600 text-red-400 hover:text-white rounded-lg border border-red-500/30 font-bold text-xs transition"
              >
                Deactivate 2FA Protection
              </button>
            </div>
          </div>
        </div>

        {/* 🏢 B2B MULTI-TENANT WORKSPACE CONTROL CENTER */}
        <div className="bg-gray-800 p-8 rounded-xl border border-gray-700 space-y-6">
          <div className="border-b border-gray-700 pb-4">
            <h2 className="text-xl font-bold text-gray-200">B2B Workspace Control Center</h2>
            <p className="text-xs text-gray-400 mt-1">Provision tenant domains, isolate project environments, and execute cryptographic API key rotation.</p>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">

            {/* 1. Create Organization Component Card */}
            <div className="bg-gray-900/40 p-5 rounded-xl border border-gray-700/40 space-y-4">
              <h3 className="text-sm font-semibold text-indigo-300">Create New Tenant Organization</h3>
              <form onSubmit={async (e) => {
                e.preventDefault();
                const name = (e.target as any).orgName.value;
                const slug = (e.target as any).orgSlug.value;
                try {
                  const res = await api.post('/workspaces/orgs', { name, slug });
                  if (res.status === 201) {
                    alert(`🏆 Organization "${res.data.name}" provisioned successfully! ID: ${res.data.id}`);
                    (e.target as any).reset();
                    window.location.reload();
                  }
                } catch (err: any) {
                  alert(err.response?.data?.error || 'Failed to initialize organization workspace.');
                }
              }} className="space-y-3">
                <input type="text" name="orgName" placeholder="Organization Name (e.g., Acme Corp)" className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500" required />
                <input type="text" name="orgSlug" placeholder="Workspace Slug (e.g., acme-corp)" className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white font-mono focus:outline-none focus:border-indigo-500" required />
                <button type="submit" className="w-full py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-xs transition">
                  Provision Tenant Organization
                </button>
              </form>
            </div>

            {/* 2. Programmatic Secret Token Generator Card */}
            <div className="bg-gray-900/40 p-5 rounded-xl border border-gray-700/40 space-y-4">
              <h3 className="text-sm font-semibold text-indigo-300">Cryptographic API Key Rotation Engine</h3>
              <p className="text-xs text-gray-400 leading-relaxed">Select a project container ID to issue a cryptographically secure, high-entropy server-to-server authorization key string token.</p>

              <form onSubmit={async (e) => {
                e.preventDefault();
                const projId = (e.target as any).projectId.value.trim();
                const keyName = (e.target as any).keyName.value || 'Production Key Instance';
                try {
                  const res = await api.post(`/workspaces/projects/${projId}/keys`, { name: keyName });
                  if (res.status === 201) {
                    setModalTitle('🔑 Secure Programmatic API Token Generated');
                    setModalDescription('Copy this plaintext authorization secret string immediately. For industry data safety guidelines, it will never be revealed to your console interface dashboard again.');
                    setIsApiKeyView(true);
                    setGeneratedRecoveryCodes([res.data.plaintext_key]);
                    setShowCodesModal(true);
                    (e.target as any).reset();
                    // Auto-sync our tracking views
                    setLookupProjectId(projId);
                    fetchProjectKeys(projId);
                  }
                } catch (err: any) {
                  alert(err.response?.data?.error || 'Target workspace project container not found.');
                }
              }} className="space-y-3">
                <input type="text" name="projectId" placeholder="Project ID (e.g., proj_171855...)" className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm font-mono text-white focus:outline-none focus:border-indigo-500" required />
                <input type="text" name="keyName" placeholder="Key Token Name Descriptor" className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500" />
                <button type="submit" className="w-full py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold rounded-lg text-xs transition">
                  Generate High-Entropy API Token
                </button>
              </form>
            </div>

          </div>

          {/* Project Mapping Component Form Row - Context Scoped */}
          <form onSubmit={async (e) => {
            e.preventDefault();

            // Prevent submission if no workspace is active
            if (!activeOrgId) {
                alert("Please select a Workspace Context from the top dropdown first!");
                return;
            }

            const projName = (e.target as any).projName.value;
            const environment = (e.target as any).envProfile.value;
            try {
              // 🎯 Post directly to /projects. The backend handles the org linkage via cookie!
              const res = await api.post(`/workspaces/projects`, { name: projName, environment });
              if (res.status === 201) {
                alert(`🚀 Project "${res.data.name}" linked securely under your active Org Context! Project ID: ${res.data.id}`);
                (e.target as any).reset();
              }
            } catch (err: any) {
              alert(err.response?.data?.error || 'Failed to bind project workspace.');
            }
          }} className="bg-gray-900/20 p-5 rounded-xl border border-gray-700/60 grid grid-cols-1 md:grid-cols-3 gap-4 items-end relative overflow-hidden">

            {/* Overlay shield if no organization is selected */}
            {!activeOrgId && (
              <div className="absolute inset-0 bg-gray-900/80 backdrop-blur-sm z-10 flex items-center justify-center border border-gray-700/50 rounded-xl">
                <p className="text-sm font-bold text-amber-400">⚠️ Select a Workspace Context above to provision projects.</p>
              </div>
            )}

            <div className="space-y-1">
              <label className="text-xs font-semibold text-gray-400">Project Workspace Name</label>
              <input type="text" name="projName" placeholder="e.g., Core API Gateway" className="w-full p-2 bg-gray-800 border border-gray-700 rounded-lg text-xs text-white focus:outline-none" required disabled={!activeOrgId} />
            </div>
            <div className="space-y-1">
              <label className="text-xs font-semibold text-gray-400">Environment Deployment Tier</label>
              <select name="envProfile" className="w-full p-2 bg-gray-800 border border-gray-700 rounded-lg text-xs text-white focus:outline-none" disabled={!activeOrgId}>
                <option value="development">Development</option>
                <option value="staging">Staging</option>
                <option value="production">Production</option>
              </select>
            </div>
            <button type="submit" disabled={!activeOrgId} className="w-full py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-xs text-white transition disabled:opacity-50">
              Link Project Container
            </button>
          </form>

          {/* 🎯 Real-Time API Credentials Audit Table Block */}
          <div className="pt-4 border-t border-gray-700/60 space-y-4">
            <div className="flex flex-col md:flex-row md:items-center justify-between gap-2">
              <div>
                <h3 className="text-sm font-semibold text-indigo-300">Active Project Credentials Registry</h3>
                <p className="text-xs text-gray-400">Input a Project ID below to scan your active tracking tokens and live usage metrics.</p>
              </div>
              <div className="flex gap-2">
                <input
                  type="text"
                  placeholder="Scan Project ID..."
                  value={lookupProjectId}
                  onChange={(e) => setLookupProjectId(e.target.value.trim())}
                  className="p-2 bg-gray-900 border border-gray-700 rounded-lg text-xs font-mono text-white w-48 focus:outline-none focus:border-indigo-500"
                />
                <button
                  onClick={() => fetchProjectKeys(lookupProjectId)}
                  className="px-3 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-xs transition"
                >
                  Scan
                </button>
              </div>
            </div>

            <div className="bg-gray-900/60 rounded-xl border border-gray-700/50 overflow-hidden">
              <table className="w-full text-left text-xs border-collapse">
                <thead>
                  <tr className="bg-gray-800/80 text-gray-400 border-b border-gray-700/50">
                    <th className="p-3 font-semibold">Key Identifier Prefix</th>
                    <th className="p-3 font-semibold">Label</th>
                    <th className="p-3 font-semibold">Created Timestamp</th>
                    <th className="p-3 font-semibold text-emerald-400">Last Active Sync</th>
                    <th className="p-3 font-semibold text-right">Scope Action</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-gray-800/40 font-mono text-gray-300">
                  {activeKeys.map((key) => (
                    <tr key={key.id} className="hover:bg-gray-800/20 transition">
                      <td className="p-3 text-indigo-300 font-bold">{key.id}</td>
                      <td className="p-3 font-sans max-w-[120px] truncate">{key.name}</td>
                      <td className="p-3 text-gray-400">{key.created_at}</td>
                      <td className={`p-3 font-semibold ${key.last_used_at === 'Never Used' ? 'text-gray-500' : 'text-emerald-400'}`}>
                        {key.last_used_at}
                      </td>
                      <td className="p-3 text-right">
                        <button
                          onClick={() => handleRevokeApiKey(key.id)}
                          className="px-2.5 py-1 bg-red-950/30 hover:bg-red-600 text-red-400 hover:text-white rounded border border-red-500/20 text-[10px] font-bold transition"
                        >
                          Revoke Key
                        </button>
                      </td>
                    </tr>
                  ))}
                  {activeKeys.length === 0 && (
                    <tr>
                      <td colSpan={5} className="p-6 text-center text-gray-500 font-sans italic">
                        No active tokens found. Enter a Project ID above and hit Scan to audit registries.
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
        {/* ========================================== */}
          {/* 🤝 TEAM COLLABORATION & INVITATION ENGINE */}
          {/* ========================================== */}
          <div className="pt-8 border-t border-gray-700/60 space-y-6">
            <div className="border-b border-gray-700 pb-4">
              <h2 className="text-xl font-bold text-gray-200">Team Access Control</h2>
              <p className="text-xs text-gray-400 mt-1">Issue cryptographic invite tokens to onboard team members into your isolated tenant workspace.</p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 relative">
              {/* Overlay shield if no organization is selected */}
              {!activeOrgId && (
                <div className="absolute inset-0 bg-gray-900/80 backdrop-blur-sm z-10 flex items-center justify-center border border-gray-700/50 rounded-xl">
                  <p className="text-sm font-bold text-amber-400">⚠️ Select a Workspace Context to manage team access.</p>
                </div>
              )}

              {/* 1. Generate Invite Form */}
              <div className="bg-gray-900/40 p-5 rounded-xl border border-gray-700/40 space-y-4 md:col-span-1">
                <h3 className="text-sm font-semibold text-indigo-300">Provision New Seat</h3>
                <form onSubmit={async (e) => {
                  e.preventDefault();
                  try {
                    const res = await api.post('/workspaces/invites', { email: inviteEmail, role: inviteRole });
                    if (res.status === 201) {
                      alert(`✅ Invite generated!\n\nSend this link to the user:\n${res.data.invite_link}\n\n(Raw Token: ${res.data.raw_token})`);
                      setInviteEmail('');
                      fetchPendingInvites();
                    }
                  } catch (err: any) { alert(err.response?.data?.error || 'Failed to send invite.'); }
                }} className="space-y-3">
                  <input type="email" placeholder="Colleague's Email Address" value={inviteEmail} onChange={(e) => setInviteEmail(e.target.value)} className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500" required disabled={!activeOrgId} />
                  <select value={inviteRole} onChange={(e) => setInviteRole(e.target.value)} className="w-full p-2.5 bg-gray-800 border border-gray-700 rounded-lg text-sm text-white focus:outline-none focus:border-indigo-500" disabled={!activeOrgId}>
                    <option value="member">Standard Member</option>
                    <option value="admin">Administrator</option>
                  </select>
                  <button type="submit" disabled={!activeOrgId} className="w-full py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg font-bold text-xs transition disabled:opacity-50">
                    Generate Secure Invite Token
                  </button>
                </form>
              </div>

              {/* 2. Pending Invites Table */}
              <div className="bg-gray-900/40 rounded-xl border border-gray-700/40 overflow-hidden md:col-span-2 flex flex-col">
                <div className="p-4 border-b border-gray-700/50 bg-gray-800/50">
                  <h3 className="text-sm font-semibold text-gray-200">Pending Invitation Registry</h3>
                </div>
                <div className="overflow-x-auto">
                  <table className="w-full text-left text-xs border-collapse">
                    <thead>
                      <tr className="bg-gray-800/80 text-gray-400 border-b border-gray-700/50">
                        <th className="p-3 font-semibold">Target Email</th>
                        <th className="p-3 font-semibold">Seat Role</th>
                        <th className="p-3 font-semibold">Token Signature</th>
                        <th className="p-3 font-semibold">Status</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-gray-800/40 text-gray-300">
                      {pendingInvites.map((inv) => (
                        <tr key={inv.id} className="hover:bg-gray-800/20 transition">
                          <td className="p-3 font-semibold">{inv.email}</td>
                          <td className="p-3 uppercase text-[10px] tracking-wider text-emerald-400 font-bold">{inv.role}</td>
                          <td className="p-3 font-mono text-[10px] text-gray-500 truncate max-w-[120px]">{inv.token}</td>
                          <td className="p-3 text-amber-500 font-semibold">{inv.status}</td>
                        </tr>
                      ))}
                      {pendingInvites.length === 0 && (
                        <tr><td colSpan={4} className="p-6 text-center text-gray-500 font-sans italic">No pending invitations found for this workspace.</td></tr>
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>

            {/* 3. Token Acceptance Debugger (For Testing) */}
            <form onSubmit={async (e) => {
              e.preventDefault();
              try {
                const res = await api.post('/workspaces/invites/accept', { token: testAcceptToken });
                if (res.status === 200) {
                  alert(res.data.message);
                  setTestAcceptToken('');
                  fetchPendingInvites();
                  window.location.reload();
                }
              } catch (err: any) { alert(err.response?.data?.error || 'Failed to consume token.'); }
            }} className="bg-emerald-900/20 p-4 rounded-xl border border-emerald-700/50 flex flex-col md:flex-row gap-4 items-center">
              <div className="flex-1">
                <h3 className="text-sm font-bold text-emerald-400">🧪 Developer Tool: Simulate Token Acceptance</h3>
                <p className="text-xs text-gray-400">Normally, a user clicks a link in their email to join. For testing, paste the raw token below to consume it and claim the seat.</p>
              </div>
              <div className="flex gap-2 w-full md:w-auto">
                <input type="text" placeholder="Paste Raw Token string..." value={testAcceptToken} onChange={(e) => setTestAcceptToken(e.target.value.trim())} className="w-full md:w-64 p-2 bg-gray-900 border border-emerald-700/50 rounded-lg text-xs font-mono text-white focus:outline-none focus:border-emerald-500" required />
                <button type="submit" className="px-4 py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold rounded-lg text-xs transition whitespace-nowrap">
                  Consume Token
                </button>
              </div>
            </form>
          </div>

        {/* Dynamic 2FA Device Setup Sub-Panel */}
        {showMfaSetup && (
          <div className="bg-gray-800 p-8 rounded-xl border border-indigo-500/30 space-y-6 animate-fadeIn">
            <h2 className="text-xl font-bold text-indigo-400">Secure 2FA Device Setup</h2>
            <div className="flex flex-col md:flex-row items-center gap-8">
              <div className="p-4 bg-white rounded-lg flex items-center justify-center shadow-inner">
                {qrCodeUrl ? (
                  <QRCodeSVG value={qrCodeUrl} size={160} bgColor="#ffffff" fgColor="#000000" level="M" />
                ) : (
                  <div className="w-40 h-40 bg-gray-200 flex items-center justify-center text-center text-gray-700 font-bold p-2 text-xs">
                    Generating QR Code...
                  </div>
                )}
              </div>

              <div className="flex-1 space-y-4">
                <p className="text-sm text-gray-300">1. Open your Authenticator app (Google Authenticator, Authy, etc.).</p>
                <p className="text-sm text-gray-300">2. Scan the QR code or enter this secret key manually:</p>
                <code className="block bg-gray-900 p-2 rounded text-emerald-400 font-mono text-sm tracking-widest break-all">
                  {secretKey}
                </code>

                <div className="space-y-2 pt-2">
                  <label className="text-sm font-semibold text-gray-400">3. Enter the 6-digit code from your app:</label>
                  <div className="flex gap-2">
                    <input
                      type="text"
                      maxLength={6}
                      value={otpCode}
                      onChange={(e) => setOtpCode(e.target.value)}
                      placeholder="000000"
                      className="p-3 w-32 bg-gray-700 border border-gray-600 rounded-lg text-white font-bold text-center text-lg focus:outline-none focus:border-indigo-500"
                    />
                    <button
                      onClick={handleVerifyAndActivateMfa}
                      className="px-6 bg-emerald-600 hover:bg-emerald-500 rounded-lg font-bold text-sm transition"
                    >
                      Confirm and Activate
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Shared Token & Code Modal Overlay */}
        {showCodesModal && (
          <div className="fixed inset-0 bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 z-50 select-text animate-fadeIn">
            <div className={`bg-gray-800 border-2 rounded-2xl p-8 max-w-lg w-full space-y-6 shadow-2xl animate-scaleUp ${isApiKeyView ? 'border-emerald-500/30' : 'border-indigo-500/30'}`}>
              <div className="text-center space-y-2">
                <h3 className={`text-2xl font-bold flex items-center justify-center gap-2 ${isApiKeyView ? 'text-emerald-400' : 'text-indigo-400'}`}>
                  {modalTitle}
                </h3>
                <p className="text-xs text-gray-400 leading-relaxed px-2">{modalDescription}</p>
              </div>

              <div className="font-mono text-center">
                {isApiKeyView ? (
                  <div className="bg-gray-900 p-4 rounded-xl border border-gray-700 text-sm font-bold text-emerald-400 select-all selection:bg-emerald-500/20 break-all text-left font-mono tracking-wide">
                    {generatedRecoveryCodes[0]}
                  </div>
                ) : (
                  <div className="grid grid-cols-2 gap-3">
                    {generatedRecoveryCodes.map((code, idx) => (
                      <div key={idx} className="bg-gray-900 p-2.5 rounded-lg border border-gray-700 text-sm font-bold text-indigo-300 select-all selection:bg-indigo-500/30">
                        {code}
                      </div>
                    ))}
                  </div>
                )}
              </div>

              <div className={`p-3 border rounded-xl text-xs leading-relaxed text-center ${isApiKeyView ? 'bg-emerald-500/5 border-emerald-500/20 text-emerald-300' : 'bg-amber-500/10 border-amber-500/30 text-amber-300'}`}>
                {isApiKeyView ? (
                  <span>⚠️ Treat this token like a master production database password string. Production systems can use this signature key for zero-lag server actions.</span>
                ) : (
                  <span>⚠️ Every recovery code token can be used exactly <strong>ONCE</strong> to bypass a lost security validation device container.</span>
                )}
              </div>

              <button
                onClick={() => {
                  setShowCodesModal(false);
                  setGeneratedRecoveryCodes([]);
                }}
                className={`w-full py-3 text-white font-bold rounded-xl transition shadow-lg ${isApiKeyView ? 'bg-emerald-600 hover:bg-emerald-500' : 'bg-indigo-600 hover:bg-indigo-500'}`}
              >
                I Have Safely Documented This Content
              </button>
            </div>
          </div>
        )}

      </div>
    </div>
  );
}