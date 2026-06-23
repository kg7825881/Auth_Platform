'use client';

import React, { useState } from 'react';
import { api } from '../../lib/api';

export default function AuthPage() {
  const [isSignUp, setIsSignUp] = useState(false);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  const handleGoogleLogin = () => {
    window.location.href = "http://localhost:8000/api/v1/auth/google/login";
  };

  const handleAuthSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError('');
    setMessage('');

    try {
      if (isSignUp) {
        const res = await api.post('/auth/register', { email, password });
        if (res.status === 201) {
          setMessage('Account provisioned successfully! Please sign in.');
          setIsSignUp(false);
          setPassword('');
        }
      } else {
        const res = await api.post('/auth/login', { email, password });
        
        if (res.status === 206) {
          alert("Adaptive Security Triggered: " + res.data.message);
          return;
        }

        if (res.status === 200) {
          // Sync native backend JWT token to localStorage where api.ts interceptor expects it
          if (res.data.token) {
            localStorage.setItem('access_token', res.data.token);
          }
          window.location.href = '/dashboard';
        }
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'An authentication error occurred.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-900 flex items-center justify-center p-4">
      <div className="bg-gray-800 p-8 rounded-2xl border border-gray-700 w-full max-w-md shadow-2xl">
        
        <div className="text-center mb-8">
          <h1 className="text-2xl font-bold text-gray-100">
            {isSignUp ? 'Create an Account' : 'Welcome Back'}
          </h1>
          <p className="text-sm text-gray-400 mt-2">
            {isSignUp ? 'Provision your secure workspace.' : 'Sign in to access your platform.'}
          </p>
        </div>

        {/* 🌐 Google OAuth JIT Button */}
        <button
          onClick={handleGoogleLogin}
          className="w-full flex items-center justify-center gap-3 bg-white hover:bg-gray-50 text-gray-800 border border-gray-300 rounded-lg py-2.5 px-4 font-bold transition focus:outline-none mb-6"
        >
          <svg className="w-5 h-5" viewBox="0 0 24 24">
            <path fill="#EA4335" d="M12.24 10.285V14.4h6.887c-.275 1.565-1.88 4.604-6.887 4.604-4.33 0-7.866-3.577-7.866-8s3.536-8 7.866-8c2.46 0 4.105 1.025 5.047 1.926l3.227-3.107C18.237.944 15.442 0 12.24 0 5.58 0 0 5.37 0 12s5.58 12 12.24 12c6.96 0 11.57-4.838 11.57-11.78 0-.79-.086-1.393-.193-1.935H12.24z" />
          </svg>
          Continue with Google
        </button>

        <div className="relative my-6">
          <div className="absolute inset-0 flex items-center"><span className="w-full border-t border-gray-700" /></div>
          <div className="relative flex justify-center text-sm"><span className="px-4 bg-gray-800 text-gray-500 font-medium">or</span></div>
        </div>

        {error && <div className="mb-4 p-3 bg-red-900/30 border border-red-500/50 text-red-400 text-sm rounded-lg text-center">{error}</div>}
        {message && <div className="mb-4 p-3 bg-emerald-900/30 border border-emerald-500/50 text-emerald-400 text-sm rounded-lg text-center">{message}</div>}

        <form onSubmit={handleAuthSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-1">Email Address</label>
            <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} className="w-full p-2.5 bg-gray-900 border border-gray-700 rounded-lg text-white focus:outline-none focus:border-indigo-500 transition" required />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-1">Password</label>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} className="w-full p-2.5 bg-gray-900 border border-gray-700 rounded-lg text-white focus:outline-none focus:border-indigo-500 transition" required />
          </div>
          <button type="submit" disabled={loading} className="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white font-bold rounded-lg transition disabled:opacity-50 mt-2">
            {loading ? 'Processing...' : isSignUp ? 'Create Account' : 'Sign In'}
          </button>
        </form>

        <div className="mt-6 text-center text-sm text-gray-400">
          {isSignUp ? "Already have an account? " : "New to the platform? "}
          <button onClick={() => { setIsSignUp(!isSignUp); setError(''); setMessage(''); }} className="text-indigo-400 font-bold hover:text-indigo-300 transition">
            {isSignUp ? 'Sign in instead' : 'Create an account'}
          </button>
        </div>

      </div>
    </div>
  );
}