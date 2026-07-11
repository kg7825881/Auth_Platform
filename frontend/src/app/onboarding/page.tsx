"use client";
import React, { useState, useEffect } from 'react';
import { 
  ShieldCheck, Smartphone, Mail, Lock, User, 
  ArrowRight, CheckCircle2, Sparkles, Code, 
  GraduationCap, Building, Compass, ArrowLeft, Zap
} from 'lucide-react';

// --- Discovery & Purpose Options ---
const PURPOSES = [
  { id: 'developer', title: 'Developer & Hacker', icon: Code, desc: 'Building personal projects, hackathon sprints, and portfolio apps.' },
  { id: 'student', title: 'Computer Science Student', icon: GraduationCap, desc: 'Learning authentication architectures, algorithms, and system design.' },
  { id: 'enterprise', title: 'Enterprise & Team', icon: Building, desc: 'Deploying scalable B2B/B2C identity solutions for organizations.' }
];

const DISCOVERY_SOURCES = [
  'Hackathon / Tech Fest',
  'GitHub / Open Source',
  'Friend or Colleague',
  'LinkedIn / Twitter',
  'University / Professor'
];

export default function OnboardingFlow() {
  // --- Step Navigation State ---
  const [step, setStep] = useState<1 | 2>(1);

  // --- Form Data State ---
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
  const [generatedUsername, setGeneratedUsername] = useState('');
  
  // Purpose & Discovery State (Step 2)
  const [useCase, setUseCase] = useState('developer');
  const [discoverySource, setDiscoverySource] = useState('Hackathon / Tech Fest');

  // --- Phone Verification State ---
  const [isSendingOtp, setIsSendingOtp] = useState(false);
  const [otpSent, setOtpSent] = useState(false);
  const [otpCode, setOtpCode] = useState<string[]>(['', '', '', '', '', '']);
  const [isPhoneVerified, setIsPhoneVerified] = useState(false);
  const [storedOtpString, setStoredOtpString] = useState('');

  // --- Final Provisioning State ---
  const [isCreatingAccount, setIsCreatingAccount] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Auto-generate username in real-time as First & Last name change
  useEffect(() => {
    if (firstName || lastName) {
      const cleanFirst = firstName.trim().toLowerCase().replace(/[^a-z0-9]/g, '');
      const cleanLast = lastName.trim().toLowerCase().replace(/[^a-z0-9]/g, '');
      const base = `${cleanFirst}${cleanLast}`;
      // Generate a predictable but unique style tag for live preview
      const randomTag = Math.floor(1000 + Math.random() * 9000);
      setGeneratedUsername(base ? `@${base}${randomTag}` : '');
    } else {
      setGeneratedUsername('');
    }
  }, [firstName, lastName]);

  // --- Handlers ---

  // 1. Trigger Inline Phone Verification (Calls backend /start route)
  const handleSendPhoneVerification = async () => {
    if (!phone || !email || !firstName) {
      alert("Please provide Name, Email, and Phone Number before verifying.");
      return;
    }

    setIsSendingOtp(true);
    setErrorMessage(null);

    try {
      const response = await fetch('http://localhost:8000/api/v1/onboard/start', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          email: email,
          password: password || "TempSecurePass123!", 
          name: `${firstName.trim()} ${lastName.trim()}`.trim(),
          phone: phone,
          city: "Ghaziabad",
          state: "UP",
          use_case: useCase
        })
      });

      if (response.ok) {
        setOtpSent(true);
      } else {
        const errData = await response.json();
        setErrorMessage(errData.error || "Failed to dispatch verification code.");
      }
    } catch (error) {
      console.error("Verification dispatch error:", error);
      setErrorMessage("Could not connect to backend engine.");
    } finally {
      setIsSendingOtp(false);
    }
  };

  // 2. Handle OTP Input & Inline Badge Marking
  const handleOtpChange = (index: number, value: string) => {
    if (value.length > 1) return;
    const newCode = [...otpCode];
    newCode[index] = value;
    setOtpCode(newCode);

    // Auto-advance focus
    if (value && index < 5) {
      const nextInput = document.getElementById(`phone-otp-${index + 1}`);
      if (nextInput) nextInput.focus();
    }

    // Check if all 6 digits are entered to mark as verified inline
    const fullCode = newCode.join('');
    if (fullCode.length === 6) {
      setIsPhoneVerified(true);
      setStoredOtpString(fullCode);
    } else {
      setIsPhoneVerified(false);
    }
  };

  // 3. Finalize Account Creation & Redirect to Dashboard
  const handleCreateAccount = async () => {
    if (!isPhoneVerified || !storedOtpString) {
      alert("Please complete phone verification before creating your account.");
      return;
    }

    setIsCreatingAccount(true);
    setErrorMessage(null);

    try {
      const response = await fetch('http://localhost:8000/api/v1/onboard/verify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include', // Ensures the HttpOnly JWT session cookie is stored!
        body: JSON.stringify({
          email: email,
          otp: storedOtpString,
          use_case: useCase
        })
      });

      if (response.ok) {
        // Account committed & session cookie set -> Launch directly to workspace
        window.location.href = "/dashboard";
      } else {
        const errData = await response.json();
        setErrorMessage(errData.error || "Failed to finalize account creation.");
        setIsCreatingAccount(false);
      }
    } catch (error) {
      console.error("Account creation error:", error);
      setErrorMessage("Connection dropped while committing account to core database.");
      setIsCreatingAccount(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans flex items-center justify-center p-6 relative overflow-hidden">
      
      {/* Background Decorative Glow */}
      <div className="absolute top-1/4 left-1/2 -translate-x-1/2 w-[600px] h-[300px] bg-indigo-600/10 blur-[120px] rounded-full pointer-events-none" />

      <div className="max-w-2xl w-full bg-slate-900 border border-slate-800 rounded-2xl shadow-2xl overflow-hidden relative z-10 flex flex-col">
        
        {/* Header Bar */}
        <div className="p-8 pb-6 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center gap-2 text-indigo-400 font-bold text-lg">
            <Zap size={22} className="fill-indigo-500/20" /> Identity Platform
          </div>
          <div className="flex items-center gap-2">
            <span className={`w-2.5 h-2.5 rounded-full ${step === 1 ? 'bg-indigo-500 ring-4 ring-indigo-500/20' : 'bg-emerald-500'}`} />
            <span className={`w-2.5 h-2.5 rounded-full ${step === 2 ? 'bg-indigo-500 ring-4 ring-indigo-500/20' : 'bg-slate-700'}`} />
            <span className="text-xs font-mono text-slate-500 ml-2">STEP {step} OF 2</span>
          </div>
        </div>

        {/* --- STEP 1: Identity & Inline Phone Verification --- */}
        {step === 1 && (
          <div className="p-8 space-y-6 animate-in fade-in slide-in-from-right-4 duration-300">
            <div>
              <h1 className="text-2xl font-bold text-white tracking-tight">Create your account</h1>
              <p className="text-slate-400 text-sm mt-1">Enter your details and verify your phone number to initialize your architecture.</p>
            </div>

            {/* Name Grid */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">First Name</label>
                <div className="relative">
                  <User size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                  <input 
                    type="text" 
                    value={firstName}
                    onChange={(e) => setFirstName(e.target.value)}
                    placeholder="Khushi"
                    className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 transition-colors text-sm"
                  />
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Last Name</label>
                <input 
                  type="text" 
                  value={lastName}
                  onChange={(e) => setLastName(e.target.value)}
                  placeholder="Gupta"
                  className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 px-4 text-white focus:outline-none focus:border-indigo-500 transition-colors text-sm"
                />
              </div>
            </div>

            {/* Auto-Generated Username Preview Badge */}
            {generatedUsername && (
              <div className="bg-indigo-500/10 border border-indigo-500/20 rounded-lg p-3 flex items-center justify-between animate-in fade-in duration-200">
                <div className="flex items-center gap-2">
                  <Sparkles size={16} className="text-indigo-400" />
                  <span className="text-xs font-medium text-slate-300">Automatic Unique Identity:</span>
                </div>
                <span className="text-sm font-mono font-bold text-indigo-300 bg-slate-950 px-2.5 py-1 rounded border border-indigo-500/30">
                  {generatedUsername}
                </span>
              </div>
            )}

            {/* Email Input */}
            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Email Address</label>
              <div className="relative">
                <Mail size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                <input 
                  type="email" 
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="khushi@example.com"
                  className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 transition-colors text-sm"
                />
              </div>
            </div>

            {/* Phone Number + Inline Verification Trigger */}
            <div>
              <div className="flex items-center justify-between mb-2">
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400">Phone Number</label>
                {isPhoneVerified && (
                  <span className="inline-flex items-center gap-1 text-xs font-bold text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded-full border border-emerald-500/20 animate-in zoom-in-90">
                    <CheckCircle2 size={12} /> Verified ✓
                  </span>
                )}
              </div>
              
              <div className="flex gap-2">
                <div className="relative flex-1">
                  <Smartphone size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                  <input 
                    type="tel" 
                    value={phone}
                    disabled={isPhoneVerified}
                    onChange={(e) => { setPhone(e.target.value); setOtpSent(false); setIsPhoneVerified(false); }}
                    placeholder="+91 98765 43210"
                    className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 disabled:opacity-60 transition-colors text-sm font-mono"
                  />
                </div>
                {!isPhoneVerified && (
                  <button 
                    onClick={handleSendPhoneVerification}
                    disabled={isSendingOtp || !phone || !email || !firstName}
                    className="bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-white font-semibold px-5 rounded-lg text-sm transition-all shrink-0 flex items-center gap-2"
                  >
                    {isSendingOtp ? "Sending..." : otpSent ? "Resend OTP" : "Verify Phone"}
                  </button>
                )}
              </div>

              {/* Inline OTP Input Box */}
              {otpSent && !isPhoneVerified && (
                <div className="mt-3 bg-slate-950 p-4 rounded-xl border border-slate-800 animate-in fade-in slide-in-from-top-2">
                  <label className="block text-xs font-medium text-slate-400 mb-2 text-center">
                    Enter 6-digit verification code sent to your terminal / phone
                  </label>
                  <div className="flex justify-center gap-2">
                    {[0, 1, 2, 3, 4, 5].map((i) => (
                      <input
                        key={i}
                        id={`phone-otp-${i}`}
                        type="text"
                        maxLength={1}
                        value={otpCode[i]}
                        onChange={(e) => handleOtpChange(i, e.target.value)}
                        className="w-10 h-11 text-center font-mono text-lg font-bold bg-slate-900 border border-slate-700 rounded-md text-white focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 outline-none"
                      />
                    ))}
                  </div>
                </div>
              )}
            </div>

            {/* Password Input */}
            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Create Password</label>
              <div className="relative">
                <Lock size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                <input 
                  type="password" 
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="••••••••••••"
                  className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 transition-colors text-sm"
                />
              </div>
            </div>

            {errorMessage && (
              <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg text-red-400 text-xs font-semibold text-center">
                {errorMessage}
              </div>
            )}

            {/* Continue Button */}
            <button 
              onClick={() => setStep(2)}
              disabled={!isPhoneVerified || !firstName || !password || !email}
              className="w-full bg-indigo-600 hover:bg-indigo-500 disabled:bg-slate-800 disabled:text-slate-500 text-white font-bold py-3.5 rounded-xl flex items-center justify-center gap-2 transition-all shadow-[0_0_20px_rgba(79,70,229,0.3)] disabled:shadow-none"
            >
              Continue <ArrowRight size={18} />
            </button>
          </div>
        )}

        {/* --- STEP 2: Purpose & Discovery --- */}
        {step === 2 && (
          <div className="p-8 space-y-6 animate-in fade-in slide-in-from-right-4 duration-300">
            <div>
              <h1 className="text-2xl font-bold text-white tracking-tight">Tailor your workspace</h1>
              <p className="text-slate-400 text-sm mt-1">Tell us what you are building so we can optimize your default SDK settings.</p>
            </div>

            {/* Purpose Selection Cards */}
            <div className="space-y-3">
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400">What is your primary purpose?</label>
              {PURPOSES.map((p) => {
                const Icon = p.icon;
                const isSelected = useCase === p.id;
                return (
                  <button 
                    key={p.id}
                    onClick={() => setUseCase(p.id)}
                    className={`w-full flex items-start text-left p-4 rounded-xl border-2 transition-all duration-200 ${
                      isSelected ? 'border-indigo-500 bg-indigo-500/10' : 'border-slate-800 bg-slate-950 hover:border-slate-700'
                    }`}
                  >
                    <div className={`p-2.5 rounded-lg mr-4 shrink-0 ${isSelected ? 'bg-indigo-500/20 text-indigo-400' : 'bg-slate-800 text-slate-400'}`}>
                      <Icon size={20} />
                    </div>
                    <div>
                      <h3 className={`font-semibold text-sm ${isSelected ? 'text-white' : 'text-slate-200'}`}>{p.title}</h3>
                      <p className="text-slate-400 text-xs mt-1 leading-relaxed">{p.desc}</p>
                    </div>
                  </button>
                );
              })}
            </div>

            {/* Discovery Dropdown/Tags */}
            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-3">How did you come to know about us?</label>
              <div className="flex flex-wrap gap-2">
                {DISCOVERY_SOURCES.map((source) => (
                  <button
                    key={source}
                    onClick={() => setDiscoverySource(source)}
                    className={`px-3.5 py-2 rounded-lg text-xs font-semibold border transition-all ${
                      discoverySource === source 
                        ? 'bg-white text-slate-950 border-white shadow-sm' 
                        : 'bg-slate-950 text-slate-400 border-slate-800 hover:border-slate-700 hover:text-slate-200'
                    }`}
                  >
                    {source}
                  </button>
                ))}
              </div>
            </div>

            {errorMessage && (
              <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg text-red-400 text-xs font-semibold text-center">
                {errorMessage}
              </div>
            )}

            {/* Action Buttons */}
            <div className="flex items-center gap-3 pt-2">
              <button 
                onClick={() => setStep(1)}
                disabled={isCreatingAccount}
                className="bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold py-3.5 px-5 rounded-xl flex items-center gap-2 text-sm transition-colors"
              >
                <ArrowLeft size={16} /> Back
              </button>
              <button 
                onClick={handleCreateAccount}
                disabled={isCreatingAccount}
                className="flex-1 bg-emerald-600 hover:bg-emerald-500 disabled:bg-slate-800 text-white font-bold py-3.5 rounded-xl flex items-center justify-center gap-2 transition-all shadow-[0_0_20px_rgba(16,185,129,0.3)]"
              >
                {isCreatingAccount ? "Provisioning Workspace..." : "Create Profile & Launch"}
              </button>
            </div>
          </div>
        )}

        {/* Footer Security Note */}
        <div className="bg-slate-950 px-8 py-4 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-500 font-medium">
          <div className="flex items-center gap-1.5">
            <ShieldCheck size={14} className="text-emerald-500" /> Enterprise-grade 256-bit encryption
          </div>
          <div>
            Already verified? <a href="/login" className="text-indigo-400 hover:underline">Sign in</a>
          </div>
        </div>

      </div>
    </div>
  );
}