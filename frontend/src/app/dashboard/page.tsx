"use client";
import React, { useEffect, useState } from 'react';
import { 
  LayoutTemplate, Shield, Plus, Key, LogOut, 
  Activity, Users, Settings, Server
} from 'lucide-react';
import axios from 'axios';

// Define the shape of our instance data
interface AuthInstance {
  id: string;
  name: string;
  environment: string;
  config: any; // We'll refine this later
}

export default function Dashboard() {
  const [instances, setInstances] = useState<AuthInstance[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [userName, setUserName] = useState("Developer");

  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        // We configure Axios to ALWAYS send the HttpOnly cookie
        const api = axios.create({
          baseURL: 'http://localhost:8000/api/v1',
          withCredentials: true 
        });

        // 1. In a real flow, you might have a /me route to get the user's profile
        // 2. Fetch the instances created by this user
        const response = await api.get('/instances');
        
        if (response.data && response.data.instances) {
          setInstances(response.data.instances);
        }
      } catch (error: any) {
        console.error("Dashboard failed to load:", error);
        // If the backend says 401 Unauthorized, boot them to the login page!
        if (error.response?.status === 401) {
          window.location.href = "/login";
        }
      } finally {
        setIsLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

  const handleSignOut = () => {
    // In the future, this will call a backend /logout route to destroy the cookie
    window.location.href = "/login";
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-indigo-500"></div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans flex flex-col">
      
      {/* Top Navigation Bar */}
      <nav className="bg-slate-900 border-b border-slate-800 px-8 py-4 flex items-center justify-between sticky top-0 z-10">
        <div className="flex items-center gap-2 text-indigo-400 font-bold text-lg">
          <LayoutTemplate size={24} /> Identity Platform
        </div>
        <div className="flex items-center gap-6">
          <div className="text-sm font-medium text-slate-400">
            Welcome back, <span className="text-white">{userName}</span>
          </div>
          <button 
            onClick={handleSignOut}
            className="flex items-center gap-2 text-sm text-slate-400 hover:text-white transition-colors"
          >
            <LogOut size={16} /> Sign Out
          </button>
        </div>
      </nav>

      {/* Main Workspace Content */}
      <main className="flex-1 max-w-7xl w-full mx-auto p-8">
        
        <div className="flex items-center justify-between mb-8">
          <div>
            <h1 className="text-3xl font-bold text-white mb-2">Workspace</h1>
            <p className="text-slate-400">Manage your authentication instances and security configurations.</p>
          </div>
          <button 
            onClick={() => window.location.href = "/create-auth"}
            className="bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2.5 px-5 rounded-lg flex items-center gap-2 transition-all shadow-[0_0_15px_rgba(79,70,229,0.3)]"
          >
            <Plus size={18} /> New Instance
          </button>
        </div>

        {/* Instances Grid */}
        {instances.length === 0 ? (
          <div className="bg-slate-900/50 border border-slate-800 border-dashed rounded-2xl p-12 text-center flex flex-col items-center justify-center">
            <div className="w-16 h-16 bg-slate-800 rounded-full flex items-center justify-center mb-4">
              <Shield size={32} className="text-slate-500" />
            </div>
            <h3 className="text-xl font-bold text-white mb-2">No instances found</h3>
            <p className="text-slate-400 max-w-md mb-6">
              You haven't provisioned any authentication architectures yet. Create your first instance to get your API keys.
            </p>
            <button 
              onClick={() => window.location.href = "/create-auth"}
              className="bg-white text-slate-900 font-bold py-2.5 px-6 rounded-lg hover:bg-slate-100 transition-colors"
            >
              Create Authentication
            </button>
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {instances.map((instance) => (
              <div key={instance.id} className="bg-slate-900 border border-slate-800 rounded-xl p-6 hover:border-indigo-500/50 transition-colors group cursor-pointer">
                
                <div className="flex justify-between items-start mb-4">
                  <div className="p-2.5 bg-indigo-500/10 rounded-lg border border-indigo-500/20 text-indigo-400">
                    <Server size={24} />
                  </div>
                  <span className={`text-xs font-bold px-2.5 py-1 rounded-full ${instance.environment === 'Live' ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' : 'bg-amber-500/10 text-amber-400 border border-amber-500/20'}`}>
                    {instance.environment}
                  </span>
                </div>

                <h3 className="text-xl font-bold text-white mb-1 group-hover:text-indigo-400 transition-colors">
                  {instance.name}
                </h3>
                <p className="text-sm text-slate-500 font-mono mb-6">ID: {instance.id.split('-')[0]}...</p>

                <div className="grid grid-cols-2 gap-2 pt-4 border-t border-slate-800">
                   <div className="flex flex-col gap-1">
                      <span className="text-xs text-slate-500 font-semibold uppercase">Users</span>
                      <div className="flex items-center gap-1.5 text-sm text-slate-300">
                        <Users size={14}/> 0
                      </div>
                   </div>
                   <div className="flex flex-col gap-1">
                      <span className="text-xs text-slate-500 font-semibold uppercase">Status</span>
                      <div className="flex items-center gap-1.5 text-sm text-emerald-400">
                        <Activity size={14}/> Active
                      </div>
                   </div>
                </div>
              </div>
            ))}
          </div>
        )}

      </main>
    </div>
  );
}