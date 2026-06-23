'use client';

import React, { useState, useEffect } from 'react';
import { api } from '../../lib/api';

export default function OnboardingPage() {
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [checkingStatus, setCheckingStatus] = useState(true);

  useEffect(() => {
    // 🛡️ Security Check: Ensure the user actually needs to onboard
    const verifyOnboardingState = async () => {
      try {
        const res = await api.get('/users/me');
        // If the backend says they are already onboarded, bounce them straight to the dashboard
        if (res.data.authenticated_ctx?.onboarding_completed) {
          window.location.href = '/dashboard';
        } else {
          setCheckingStatus(false);
        }
      } catch (err) {
        // If unauthorized, push them back to login
        window.location.href = '/login';
      }
    };
    
    verifyOnboardingState();
  }, []);

  const handleCompleteSetup = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      // 🚀 Send the profile variables to our new backend PUT endpoint
      const res = await api.put('/users/profile', {
        first_name: firstName,
        last_name: lastName,
      });

      if (res.status === 200) {
        // Success! Route the user to the protected dashboard
        window.location.href = '/dashboard';
      }
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to synchronize profile. Please try again.');
      setLoading(false);
    }
  };

  // Show a loading state while we verify their session claims
  if (checkingStatus) {
    return (
      <div className="min-h-screen bg-gray-900 flex items-center justify-center">
        <div className="text-indigo-400 font-bold animate-pulse">Verifying Identity State...</div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-900 flex items-center justify-center p-6 select-none">
      <div className="bg-gray-800 p-10 rounded-2xl border border-gray-700 w-full max-w-md shadow-2xl animate-fadeIn">
        
        <div className="text-center space-y-2 mb-8">
          <h1 className="text-3xl font-bold text-white">Welcome Aboard</h1>
          <p className="text-sm text-gray-400">
            Let's finish setting up your account so you can access the workspace control center.
          </p>
        </div>

        {error && (
          <div className="mb-6 p-3 bg-red-500/10 border border-red-500/50 rounded-lg text-red-400 text-sm text-center font-semibold">
            {error}
          </div>
        )}

        <form onSubmit={handleCompleteSetup} className="space-y-5">
          <div className="space-y-1">
            <label className="text-xs font-semibold text-gray-400 uppercase tracking-wider">First Name</label>
            <input
              type="text"
              value={firstName}
              onChange={(e) => setFirstName(e.target.value)}
              placeholder="e.g., Ada"
              className="w-full p-3 bg-gray-900 border border-gray-700 rounded-xl text-sm text-white focus:outline-none focus:border-indigo-500 transition"
              required
            />
          </div>

          <div className="space-y-1">
            <label className="text-xs font-semibold text-gray-400 uppercase tracking-wider">Last Name</label>
            <input
              type="text"
              value={lastName}
              onChange={(e) => setLastName(e.target.value)}
              placeholder="e.g., Lovelace"
              className="w-full p-3 bg-gray-900 border border-gray-700 rounded-xl text-sm text-white focus:outline-none focus:border-indigo-500 transition"
              required
            />
          </div>

          <button
            type="submit"
            disabled={loading || !firstName || !lastName}
            className="w-full py-3.5 mt-4 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl font-bold text-sm transition disabled:opacity-50 disabled:cursor-not-allowed shadow-lg shadow-indigo-500/20"
          >
            {loading ? 'Provisioning Profile...' : 'Complete Setup'}
          </button>
        </form>

      </div>
    </div>
  );
}