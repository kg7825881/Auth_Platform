"use client";
import React, { useState, useEffect } from 'react';
import { 
  ShieldCheck, Smartphone, Mail, Lock, User, 
  ArrowRight, CheckCircle2, Sparkles, Code, 
  GraduationCap, Building, ArrowLeft, Zap
} from 'lucide-react';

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
  const [step, setStep] = useState<1 | 2>(1);

  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
  const [username, setUsername] = useState('');
  const [isUsernameEdited, setIsUsernameEdited] = useState(false);
  
  const [useCase, setUseCase] = useState('developer');
  const [discoverySource, setDiscoverySource] = useState('Hackathon / Tech Fest');

  const [isSendingOtp, setIsSendingOtp] = useState(false);
  const [otpSent, setOtpSent] = useState(false);
  const [otpCode, setOtpCode] = useState<string[]>(['', '', '', '', '', '']);
  const [isPhoneVerified, setIsPhoneVerified] = useState(false);
  const [isVerifyingOtp, setIsVerifyingOtp] = useState(false);

  const [isCreatingAccount, setIsCreatingAccount] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Auto-generate username only if user hasn't explicitly edited it manually
  useEffect(() => {
    if (!isUsernameEdited && (firstName || lastName)) {
      const cleanFirst = firstName.trim().toLowerCase().replace(/[^a-z0-9]/g, '');
      const cleanLast = lastName.trim().toLowerCase().replace(/[^a-z0-9]/g, '');
      const base = `${cleanFirst}${cleanLast}`;
      setUsername(base ? `@${base}${Math.floor(1000 + Math.random() * 9000)}` : '');
    }
  }, [firstName, lastName, isUsernameEdited]);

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
          email, password: password || "TempSecurePass123!",
          firstName: firstName.trim(), lastName: lastName.trim(),
          phone, city: "Ghaziabad", state: "UP", use_case: useCase
        })
      });
      if (response.ok) {
        setOtpSent(true);
        setOtpCode(['', '', '', '', '', '']);
        setIsPhoneVerified(false);
      } else {
        const errData = await response.json();
        setErrorMessage(errData.error || "Failed to dispatch verification code.");
      }
    } catch (error) {
      setErrorMessage("Could not connect to backend engine.");
    } finally {
      setIsSendingOtp(false);
    }
  };

  const handleOtpChange = async (index: number, value: string) => {
    if (value.length > 1) return;
    const newCode = [...otpCode];
    newCode[index] = value;
    setOtpCode(newCode);

    if (value && index < 5) {
      const nextInput = document.getElementById(`phone-otp-${index + 1}`);
      if (nextInput) nextInput.focus();
    }

    const fullCode = newCode.join('');
    if (fullCode.length === 6) {
      setIsVerifyingOtp(true);
      setErrorMessage(null);
      try {
        const response = await fetch('http://localhost:8000/api/v1/onboard/verify-phone', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          credentials: 'include',
          body: JSON.stringify({ email, otp: fullCode })
        });
        if (response.ok) {
          setIsPhoneVerified(true);
        } else {
          const errData = await response.json();
          setErrorMessage(errData.error || "Invalid verification code.");
          setIsPhoneVerified(false);
        }
      } catch (error) {
        setErrorMessage("Network error verifying security token.");
      } finally {
        setIsVerifyingOtp(false);
      }
    }
  };

  const handleCreateAccount = async () => {
    if (!isPhoneVerified) {
      alert("Please complete phone verification before creating your account.");
      return;
    }
    setIsCreatingAccount(true);
    setErrorMessage(null);
    try {
      const response = await fetch('http://localhost:8000/api/v1/onboard/verify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          email, username, useCase, discoverySource
        })
      });
      if (response.ok) {
        window.location.href = "/dashboard";
      } else {
        const errData = await response.json();
        setErrorMessage(errData.error || "Failed to finalize account creation.");
        setIsCreatingAccount(false);
      }
    } catch (error) {
      setErrorMessage("Connection dropped while committing account configuration.");
      setIsCreatingAccount(false);
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans flex items-center justify-center p-6 relative">
      <div className="absolute top-1/4 left-1/2 -translate-x-1/2 w-[600px] h-[300px] bg-indigo-600/10 blur-[120px] rounded-full pointer-events-none" />
      <div className="max-w-2xl w-full bg-slate-900 border border-slate-800 rounded-2xl shadow-2xl overflow-hidden relative z-10 flex flex-col">
        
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

        {step === 1 && (
          <div className="p-8 space-y-6 animate-in fade-in duration-300">
            <div>
              <h1 className="text-2xl font-bold text-white tracking-tight">Create your account</h1>
              <p className="text-slate-400 text-sm mt-1">Enter your details and verify your phone number to initialize your architecture.</p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">First Name</label>
                <div className="relative">
                  <User size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                  <input type="text" value={firstName} onChange={(e) => setFirstName(e.target.value)} placeholder="Khushi" className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 text-sm"/>
                </div>
              </div>
              <div>
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Last Name</label>
                <input type="text" value={lastName} onChange={(e) => setLastName(e.target.value)} placeholder="Gupta" className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 px-4 text-white focus:outline-none focus:border-indigo-500 text-sm"/>
              </div>
            </div>

            {/* 🎯 EDITABLE USERNAME BOX */}
            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Unique Identity Tag</label>
              <div className="relative">
                <Sparkles size={16} className="absolute left-3.5 top-3.5 text-indigo-400" />
                <input 
                  type="text" 
                  value={username} 
                  onChange={(e) => { setUsername(e.target.value); setIsUsernameEdited(true); }} 
                  placeholder="@username" 
                  className="w-full bg-slate-950 border border-indigo-500/20 rounded-lg py-3 pl-10 pr-4 font-mono text-sm font-bold text-indigo-300 focus:outline-none focus:border-indigo-500"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Email Address</label>
              <div className="relative">
                <Mail size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="khushi@example.com" className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 text-sm"/>
              </div>
            </div>

            <div>
              <div className="flex items-center justify-between mb-2">
                <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400">Phone Number</label>
                {isPhoneVerified && (
                  <span className="inline-flex items-center gap-1 text-xs font-bold text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded-full border border-emerald-500/20">
                    <CheckCircle2 size={12} /> Verified ✓
                  </span>
                )}
              </div>
              <div className="flex gap-2">
                <div className="relative flex-1">
                  <Smartphone size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                  <input type="tel" value={phone} disabled={isPhoneVerified} onChange={(e) => { setPhone(e.target.value); setOtpSent(false); setIsPhoneVerified(false); }} placeholder="+91 98765 43210" className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 font-mono text-sm"/>
                </div>
                {!isPhoneVerified && (
                  <button onClick={handleSendPhoneVerification} disabled={isSendingOtp || !phone || !email || !firstName} className="bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-white font-semibold px-5 rounded-lg text-sm transition-all flex items-center gap-2">
                    {isSendingOtp ? "Sending..." : otpSent ? "Resend OTP" : "Verify Phone"}
                  </button>
                )}
              </div>

              {/* 🎯 CONDITIONAL WRAPPER: Remains visible until backend returns success */}
              {otpSent && !isPhoneVerified && (
                <div className="mt-3 bg-slate-950 p-4 rounded-xl border border-slate-800 animate-in fade-in duration-200">
                  <label className="block text-xs font-medium text-slate-400 mb-2 text-center">
                    {isVerifyingOtp ? "Authenticating security token..." : "Enter 6-digit verification code sent to your terminal"}
                  </label>
                  <div className="flex justify-center gap-2">
                    {[0, 1, 2, 3, 4, 5].map((i) => (
                      <input
                        key={i} id={`phone-otp-${i}`} type="text" maxLength={1} value={otpCode[i]}
                        onChange={(e) => handleOtpChange(i, e.target.value)}
                        className="w-10 h-11 text-center font-mono text-lg font-bold bg-slate-900 border border-slate-700 rounded-md text-white focus:border-indigo-500 outline-none"
                      />
                    ))}
                  </div>
                </div>
              )}
            </div>

            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-2">Create Password</label>
              <div className="relative">
                <Lock size={16} className="absolute left-3.5 top-3.5 text-slate-500" />
                <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="••••••••••••" className="w-full bg-slate-950 border border-slate-800 rounded-lg py-3 pl-10 pr-4 text-white focus:outline-none focus:border-indigo-500 text-sm"/>
              </div>
            </div>

            {errorMessage && (
              <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg text-red-400 text-xs font-semibold text-center">
                {errorMessage}
              </div>
            )}

            <button 
              onClick={() => setStep(2)} disabled={!isPhoneVerified || !firstName || !password || !email}
              className="w-full bg-indigo-600 hover:bg-indigo-500 disabled:bg-slate-800 disabled:text-slate-500 text-white font-bold py-3.5 rounded-xl flex items-center justify-center gap-2 transition-all shadow-[0_0_20px_rgba(79,70,229,0.3)] disabled:shadow-none"
            >
              Continue <ArrowRight size={18} />
            </button>
          </div>
        )}

        {step === 2 && (
          <div className="p-8 space-y-6 animate-in fade-in duration-300">
            <div>
              <h1 className="text-2xl font-bold text-white tracking-tight">Tailor your workspace</h1>
              <p className="text-slate-400 text-sm mt-1">Tell us what you are building so we can optimize your default SDK settings.</p>
            </div>

            <div className="space-y-3">
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400">What is your primary purpose?</label>
              {PURPOSES.map((p) => {
                const Icon = p.icon;
                return (
                  <button key={p.id} onClick={() => setUseCase(p.id)} className={`w-full flex items-start text-left p-4 rounded-xl border-2 transition-all duration-200 ${useCase === p.id ? 'border-indigo-500 bg-indigo-500/10' : 'border-slate-800 bg-slate-950 hover:border-slate-700'}`}>
                    <div className={`p-2.5 rounded-lg mr-4 shrink-0 ${useCase === p.id ? 'bg-indigo-500/20 text-indigo-400' : 'bg-slate-800 text-slate-400'}`}><Icon size={20} /></div>
                    <div>
                      <h3 className={`font-semibold text-sm ${useCase === p.id ? 'text-white' : 'text-slate-200'}`}>{p.title}</h3>
                      <p className="text-slate-400 text-xs mt-1 leading-relaxed">{p.desc}</p>
                    </div>
                  </button>
                );
              })}
            </div>

            <div>
              <label className="block text-xs font-semibold uppercase tracking-wider text-slate-400 mb-3">How did you come to know about us?</label>
              <div className="flex flex-wrap gap-2">
                {DISCOVERY_SOURCES.map((source) => (
                  <button key={source} onClick={() => setDiscoverySource(source)} className={`px-3.5 py-2 rounded-lg text-xs font-semibold border transition-all ${discoverySource === source ? 'bg-white text-slate-950 border-white' : 'bg-slate-950 text-slate-400 border-slate-800 hover:border-slate-700'}`}>
                    {source}
                  </button>
                ))}
              </div>
            </div>

            {errorMessage && <div className="p-3 bg-red-500/10 border border-red-500/20 rounded-lg text-red-400 text-xs font-semibold text-center">{errorMessage}</div>}

            <div className="flex items-center gap-3 pt-2">
              <button onClick={() => setStep(1)} disabled={isCreatingAccount} className="bg-slate-800 hover:bg-slate-700 text-slate-300 font-semibold py-3.5 px-5 rounded-xl flex items-center gap-2 text-sm"><ArrowLeft size={16} /> Back</button>
              <button onClick={handleCreateAccount} disabled={isCreatingAccount} className="flex-1 bg-emerald-600 hover:bg-emerald-500 disabled:bg-slate-800 text-white font-bold py-3.5 rounded-xl flex items-center justify-center gap-2 transition-all shadow-[0_0_20px_rgba(16,185,129,0.3)]">
                {isCreatingAccount ? "Provisioning Workspace..." : "Create Profile & Launch"}
              </button>
            </div>
          </div>
        )}

        <div className="bg-slate-950 px-8 py-4 border-t border-slate-800/80 flex items-center justify-between text-xs text-slate-500">
          <div className="flex items-center gap-1.5"><ShieldCheck size={14} className="text-emerald-500" /> Enterprise-grade 256-bit encryption</div>
          <div>Already verified? <a href="/login" className="text-indigo-400 hover:underline">Sign in</a></div>
        </div>

      </div>
    </div>
  );
}