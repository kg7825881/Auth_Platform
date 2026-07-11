"use client";
import React, { useState } from 'react';
import { 
  Settings, LayoutTemplate, ShieldCheck, Mail, Smartphone, 
  User, CheckCircle2, ChevronRight, Zap, ArrowLeft,
  Building, Code, GraduationCap
} from 'lucide-react';

// --- Configuration Data ---
const PERSONAS = [
  { id: 'developer', title: 'Your customers', icon: Code, desc: 'B2C applications and SaaS platforms.' },
  { id: 'internal', title: 'Your internal team', icon: Building, desc: 'Employee portals and admin dashboards.' },
  { id: 'both', title: 'Both', icon: GraduationCap, desc: 'Complex setups with distinct user pools.' }
];

export default function CreateAuthWizard() {
  // --- Master Configuration State ---
  const [config, setConfig] = useState({
    appName: 'My Application',
    environment: 'Sandbox',
    audience: 'developer', // 'developer' (customers), 'internal', 'both'
    multiTenant: false,
    providers: {
      email: true,
      phone: false,
      username: false,
      google: true,
      github: false,
    },
    collectFields: {
      name: true,
      company: false
    }
  });

  // --- Wizard & UI State ---
  const [currentStep, setCurrentStep] = useState(1);
  const [previewTab, setPreviewTab] = useState<'signin' | 'signup'>('signup');
  
  const [verificationEmail, setVerificationEmail] = useState('');
  const [isOtpSent, setIsOtpSent] = useState(false);
  const [verificationCode, setVerificationCode] = useState<string[]>(['', '', '', '', '', '']);
  const [isVerifying, setIsVerifying] = useState(false);

  // Provisioning State
  const [isProvisioning, setIsProvisioning] = useState(false);
  const [provisionError, setProvisionError] = useState<string | null>(null);

  // --- Handlers ---
  const handleProviderToggle = (provider: keyof typeof config.providers) => {
    setConfig(prev => ({
      ...prev,
      providers: { ...prev.providers, [provider]: !prev.providers[provider] }
    }));
  };

  const handleFieldToggle = (field: keyof typeof config.collectFields) => {
    setConfig(prev => ({
      ...prev,
      collectFields: { ...prev.collectFields, [field]: !prev.collectFields[field] }
    }));
  };

  const nextStep = () => setCurrentStep(prev => prev + 1);
  const prevStep = () => setCurrentStep(prev => prev - 1);

  const handleSendCode = async () => {
    if (!verificationEmail) return;
    
    try {
      const response = await fetch('http://localhost:8000/api/v1/onboard/start', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          email: verificationEmail,
          password: "SecurePassword123!", 
          name: "Khushi Gupta",           
          city: "Ghaziabad",              
          state: "UP",                    
          phone: "555-0000",
          use_case: "developer"           
        })
      });

      if (response.ok) {
        setIsOtpSent(true);
      } else {
        console.error("Failed to start onboarding");
      }
    } catch (error) {
      console.error("API connection error:", error);
    }
  };

  const handleVerifyOTP = async () => {
    setIsVerifying(true);
    
    try {
      const response = await fetch('http://localhost:8000/api/v1/onboard/verify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          email: verificationEmail,
          otp: verificationCode.join('')
        })
      });

      if (response.ok) {
        // Verification successful, move to final step
        setCurrentStep(5); 
      } else {
        alert("Invalid or expired OTP code.");
      }
    } catch (error) {
      console.error("API connection error:", error);
    } finally {
      setIsVerifying(false);
    }
  };

  const handleCodeChange = (index: number, value: string) => {
    if (value.length > 1) return; // Prevent multiple chars
    const newCode = [...verificationCode];
    newCode[index] = value;
    setVerificationCode(newCode);
    
    // Auto-advance focus
    if (value && index < 5) {
      const nextInput = document.getElementById(`otp-${index + 1}`);
      if(nextInput) nextInput.focus();
    }
  };

  const handleProvisionInstance = async () => {
    setIsProvisioning(true);
    setProvisionError(null);

    try {
      const response = await fetch('http://localhost:8000/api/v1/instances', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          appName: config.appName,
          environment: config.environment,
          audience: config.audience,
          multiTenant: config.multiTenant,
          providers: config.providers
        })
      });

      if (!response.ok) throw new Error("Failed to provision instance");
      
      // Success! Navigate to dashboard
      window.location.href = "/dashboard"; 
    } catch (err) {
      console.error(err);
      setProvisionError("Could not connect to backend. Is the server running?");
      setIsProvisioning(false);
    }
  };

  // --- Reusable Icons ---
  const GoogleIcon = () => (
    <svg className="w-5 h-5 mr-2" viewBox="0 0 24 24">
      <path fill="#EA4335" d="M12.24 10.285V14.4h6.887c-.275 1.565-1.88 4.604-6.887 4.604-4.33 0-7.866-3.577-7.866-8s3.536-8 7.866-8c2.46 0 4.105 1.025 5.047 1.926l3.227-3.107C18.237.944 15.442 0 12.24 0 5.58 0 0 5.37 0 12s5.58 12 12.24 12c6.96 0 11.57-4.838 11.57-11.78 0-.79-.086-1.393-.193-1.935H12.24z" />
    </svg>
  );

  const GithubIcon = () => (
    <svg className="w-5 h-5 mr-2" fill="currentColor" viewBox="0 0 24 24">
      <path fillRule="evenodd" clipRule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" />
    </svg>
  );

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 font-sans flex flex-col md:flex-row">
      
      {/* LEFT PANEL: The Configuration Wizard */}
      <div className="w-full md:w-5/12 bg-slate-900 border-r border-slate-800 p-8 overflow-y-auto h-screen custom-scrollbar relative flex flex-col">
        
        {/* Header */}
        <div className="mb-8 shrink-0">
          <div className="flex items-center gap-2 text-indigo-400 font-bold mb-1">
            <LayoutTemplate size={20} /> Identity Platform
          </div>
          <h1 className="text-2xl font-bold text-white">
            {currentStep === 1 && "Create Authentication"}
            {currentStep === 2 && "Target Audience"}
            {currentStep === 3 && "Auth Methods & Fields"}
            {currentStep === 4 && "Verify Your Email"}
            {currentStep === 5 && "Instance Generated"}
          </h1>
          {currentStep < 4 && (
            <p className="text-slate-400 text-sm mt-1">Changes are instantly reflected in the live preview.</p>
          )}
        </div>

        {/* Wizard Steps Content */}
        <div className="flex-1 overflow-y-auto pr-2 pb-20">
          
          {/* STEP 1: Name & Environment */}
          {currentStep === 1 && (
            <div className="space-y-6 animate-in fade-in slide-in-from-left-4 duration-500">
              <div className="bg-slate-800/50 border border-slate-700 p-4 rounded-xl">
                <p className="text-sm text-slate-300 mb-4">
                  Give your instance a name and choose an environment. 
                  Sandbox is default to prevent accidental production changes.
                </p>
                <div className="space-y-4">
                  <div>
                    <label className="block text-sm font-semibold text-slate-300 mb-2">Application Name</label>
                    <input 
                      type="text" 
                      value={config.appName}
                      onChange={(e) => setConfig({...config, appName: e.target.value})}
                      className="w-full bg-slate-950 border border-slate-700 rounded-lg p-3 text-white focus:outline-none focus:border-indigo-500 transition-colors"
                      placeholder="e.g., Acme Prod"
                    />
                  </div>

                  <div>
                    <label className="block text-sm font-semibold text-slate-300 mb-2">Environment Tier</label>
                    <div className="flex bg-slate-950 rounded-lg p-1 border border-slate-800">
                      <button 
                        onClick={() => setConfig({...config, environment: 'Sandbox'})}
                        className={`flex-1 py-2 text-sm font-bold rounded-md transition-all ${config.environment === 'Sandbox' ? 'bg-slate-800 text-white shadow-sm' : 'text-slate-500 hover:text-slate-300'}`}
                      >
                        Sandbox
                      </button>
                      <button 
                        onClick={() => setConfig({...config, environment: 'Live'})}
                        className={`flex-1 py-2 text-sm font-bold rounded-md transition-all ${config.environment === 'Live' ? 'bg-indigo-600 text-white shadow-sm' : 'text-slate-500 hover:text-slate-300'}`}
                      >
                        Live Production
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )}

          {/* STEP 2: Audience & Multi-tenant */}
          {currentStep === 2 && (
            <div className="space-y-6 animate-in fade-in slide-in-from-right-4 duration-500">
              <div>
                <label className="block text-sm font-semibold text-slate-300 mb-3">Who will be authenticating?</label>
                <div className="space-y-3">
                  {PERSONAS.map(p => {
                    const Icon = p.icon;
                    const isSelected = config.audience === p.id;
                    return (
                      <button 
                        key={p.id}
                        onClick={() => setConfig({...config, audience: p.id})}
                        className={`w-full flex items-start text-left p-4 rounded-xl border-2 transition-all duration-200 ${
                          isSelected ? 'border-indigo-500 bg-indigo-500/10' : 'border-slate-800 bg-slate-950 hover:border-slate-700'
                        }`}
                      >
                        <div className={`p-2 rounded-lg mr-4 shrink-0 ${isSelected ? 'bg-indigo-500/20 text-indigo-400' : 'bg-slate-800 text-slate-400'}`}>
                          <Icon size={20} />
                        </div>
                        <div>
                          <h3 className={`font-semibold text-sm ${isSelected ? 'text-white' : 'text-slate-200'}`}>{p.title}</h3>
                          <p className="text-slate-400 text-xs mt-1">{p.desc}</p>
                        </div>
                      </button>
                    )
                  })}
                </div>
              </div>

              <div className="pt-4 border-t border-slate-800">
                <label className="block text-sm font-semibold text-slate-300 mb-2">Do you need multi-tenant support?</label>
                <p className="text-xs text-slate-400 mb-4">Will your product have organizations or teams that need isolated user pools?</p>
                <ToggleRow 
                  label="Enable Organizations" 
                  icon={<Building size={16}/>}
                  active={config.multiTenant} 
                  onClick={() => setConfig({...config, multiTenant: !config.multiTenant})} 
                />
              </div>
            </div>
          )}

          {/* STEP 3: Methods & Fields */}
          {currentStep === 3 && (
            <div className="space-y-8 animate-in fade-in slide-in-from-right-4 duration-500">
              <div className="space-y-4">
                <label className="block text-sm font-semibold text-slate-300 border-b border-slate-800 pb-2">Login Methods</label>
                <div className="space-y-3">
                  <ToggleRow label="Email & Password" icon={<Mail size={16}/>} active={config.providers.email} onClick={() => handleProviderToggle('email')} />
                  <ToggleRow label="Phone Number (SMS)" icon={<Smartphone size={16}/>} active={config.providers.phone} onClick={() => handleProviderToggle('phone')} />
                  <ToggleRow label="Username" icon={<User size={16}/>} active={config.providers.username} onClick={() => handleProviderToggle('username')} />
                  <div className="pt-2 border-t border-slate-800/50">
                    <ToggleRow label="Google OAuth" icon={<GoogleIcon/>} active={config.providers.google} onClick={() => handleProviderToggle('google')} />
                    <ToggleRow label="GitHub OAuth" icon={<GithubIcon/>} active={config.providers.github} onClick={() => handleProviderToggle('github')} />
                  </div>
                </div>
              </div>

              <div className="space-y-4">
                <label className="block text-sm font-semibold text-slate-300 border-b border-slate-800 pb-2">Sign-up Fields</label>
                <div className="space-y-3">
                  <ToggleRow label="Full Name" active={config.collectFields.name} onClick={() => handleFieldToggle('name')} />
                  <ToggleRow label="Company / Organization" active={config.collectFields.company} onClick={() => handleFieldToggle('company')} />
                </div>
              </div>
            </div>
          )}

          {/* STEP 4: Verification */}
          {currentStep === 4 && (
            <div className="flex flex-col items-center justify-center h-full text-center animate-in fade-in zoom-in-95 duration-500 pt-10">
               <div className="w-16 h-16 bg-indigo-500/10 rounded-full flex items-center justify-center mb-6 border border-indigo-500/20">
                <ShieldCheck size={32} className="text-indigo-400" />
              </div>
              <h2 className="text-xl font-bold text-white mb-2">Verify your identity</h2>
              <p className="text-slate-400 text-sm mb-8 max-w-sm">
                Before we generate your architecture, we need to verify your email.
              </p>

              <div className="w-full space-y-4 text-left">
                {!isOtpSent ? (
                   <div>
                    <label className="block text-sm font-medium text-slate-400 mb-1">Your Email Address</label>
                    <div className="flex gap-2">
                       <input 
                        type="email" 
                        value={verificationEmail}
                        onChange={(e) => setVerificationEmail(e.target.value)}
                        placeholder="admin@company.com"
                        className="flex-1 bg-slate-950 border border-slate-800 rounded-lg py-3 px-4 text-white focus:outline-none focus:border-indigo-500 transition-all"
                      />
                      <button 
                        onClick={handleSendCode} 
                        className="bg-slate-800 hover:bg-slate-700 text-white px-4 rounded-lg font-medium transition-colors"
                      >
                        Send Code
                      </button>
                    </div>
                  </div>
                ) : (
                  <div className="animate-in fade-in slide-in-from-bottom-2">
                     <label className="block text-sm font-medium text-slate-400 mb-3 text-center">Enter 6-digit code sent to {verificationEmail}</label>
                     <div className="flex justify-center gap-2 mb-6">
                        {[0,1,2,3,4,5].map((i) => (
                           <input
                            key={i}
                            id={`otp-${i}`}
                            type="text"
                            maxLength={1}
                            value={verificationCode[i]}
                            onChange={(e) => handleCodeChange(i, e.target.value)}
                            className="w-10 h-12 text-center text-lg font-bold bg-slate-950 border border-slate-700 rounded-md text-white focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 outline-none"
                           />
                        ))}
                     </div>
                     <button 
                      onClick={handleVerifyOTP}
                      disabled={isVerifying || verificationCode.join('').length !== 6}
                      className="w-full bg-indigo-600 hover:bg-indigo-500 disabled:bg-slate-800 disabled:text-slate-500 text-white font-bold py-3 rounded-lg flex items-center justify-center gap-2 transition-all shadow-[0_0_15px_rgba(79,70,229,0.3)]"
                    >
                      {isVerifying ? <span className="animate-pulse">Verifying...</span> : 'Verify & Generate'}
                    </button>
                  </div>
                )}
              </div>
            </div>
          )}

          {/* STEP 5: Success / Payload */}
          {currentStep === 5 && (
            <div className="flex flex-col items-center justify-center h-full text-center animate-in fade-in zoom-in-95 duration-500 pt-10">
              <div className="w-20 h-20 bg-emerald-500/10 rounded-full flex items-center justify-center mb-6 border border-emerald-500/20">
                <CheckCircle2 size={40} className="text-emerald-400" />
              </div>
              <h2 className="text-2xl font-bold text-white mb-2">Instance Generated</h2>
              <p className="text-slate-400 text-sm mb-8 max-w-sm">
                Your authentication architecture has been successfully provisioned. Here is the configuration payload ready for the backend.
              </p>
              
              <div className="bg-slate-950 p-4 rounded-xl border border-slate-800 w-full text-left font-mono text-xs text-indigo-300 overflow-x-auto max-h-64 overflow-y-auto mb-8">
                <pre>{JSON.stringify(config, null, 2)}</pre>
              </div>

              <button 
                onClick={handleProvisionInstance}
                disabled={isProvisioning}
                className="bg-white text-slate-900 font-bold py-3 px-8 rounded-lg hover:bg-slate-100 transition-colors disabled:opacity-50"
              >
                {isProvisioning ? "Provisioning..." : "Go to Dashboard"}
              </button>
              {provisionError && (
                <p className="text-red-500 text-sm mt-4 font-semibold">{provisionError}</p>
              )}
            </div>
          )}
        </div>

        {/* Wizard Footer Navigation (Sticky) */}
        {currentStep < 4 && (
          <div className="absolute bottom-0 left-0 right-0 p-8 bg-gradient-to-t from-slate-900 via-slate-900 to-transparent flex justify-between items-center">
            {currentStep > 1 ? (
              <button 
                onClick={prevStep}
                className="flex items-center gap-2 text-slate-400 hover:text-white font-medium transition-colors"
              >
                <ArrowLeft size={16} /> Back
              </button>
            ) : <div></div>}
            
            <button 
              onClick={nextStep}
              className="bg-indigo-600 hover:bg-indigo-500 text-white font-bold py-2.5 px-6 rounded-lg flex items-center gap-2 transition-all shadow-[0_0_15px_rgba(79,70,229,0.3)]"
            >
              {currentStep === 3 ? 'Review & Verify' : 'Continue'} <ChevronRight size={16} />
            </button>
          </div>
        )}
      </div>

      {/* RIGHT PANEL: Live Preview Area */}
      <div className="w-full md:w-7/12 bg-slate-950 flex flex-col items-center justify-center relative p-8 h-screen overflow-y-auto">
        
        {/* Preview Tabs - Only show when configuring Auth (Steps 1-3) */}
        {currentStep < 4 && (
          <div className="absolute top-8 flex bg-slate-900 rounded-full p-1 border border-slate-800 shadow-xl z-10">
            <button 
              onClick={() => setPreviewTab('signin')}
              className={`px-6 py-2 text-sm font-bold rounded-full transition-all ${previewTab === 'signin' ? 'bg-slate-700 text-white' : 'text-slate-400 hover:text-white'}`}
            >
              Sign In Preview
            </button>
            <button 
              onClick={() => setPreviewTab('signup')}
              className={`px-6 py-2 text-sm font-bold rounded-full transition-all ${previewTab === 'signup' ? 'bg-slate-700 text-white' : 'text-slate-400 hover:text-white'}`}
            >
              Sign Up Preview
            </button>
          </div>
        )}

        {/* Dynamic Context Header */}
        {currentStep < 4 && (
          <div className="absolute top-24 text-center">
            <p className="text-slate-500 text-sm font-mono tracking-widest uppercase">
              LIVE PREVIEW: {config.environment.toUpperCase()}
            </p>
          </div>
        )}

        {/* The Live Auth Component Mockup */}
        <div className={`w-full max-w-md bg-white rounded-2xl shadow-2xl border border-slate-200 overflow-hidden text-slate-900 transition-all duration-500 ${currentStep >= 4 ? 'opacity-30 blur-sm pointer-events-none scale-95' : 'scale-100'}`}>
          <div className="p-8">
            <div className="text-center mb-8">
              <h2 className="text-2xl font-bold text-slate-900">
                {previewTab === 'signin' ? `Sign in to ${config.appName}` : `Create your ${config.appName} account`}
              </h2>
              <p className="text-slate-500 text-sm mt-2">
                {previewTab === 'signin' ? 'Welcome back! Please enter your details.' : 'Join us to get started.'}
              </p>
            </div>

            {/* Social Providers Block */}
            {(config.providers.google || config.providers.github) && (
              <div className="space-y-3 mb-6 animate-in fade-in slide-in-from-top-2">
                {config.providers.google && (
                  <button className="w-full flex items-center justify-center border border-slate-300 rounded-lg py-2.5 px-4 font-bold text-slate-700 hover:bg-slate-50 transition-colors">
                    <GoogleIcon /> Continue with Google
                  </button>
                )}
                {config.providers.github && (
                  <button className="w-full flex items-center justify-center bg-slate-900 text-white rounded-lg py-2.5 px-4 font-bold hover:bg-slate-800 transition-colors">
                    <GithubIcon /> Continue with GitHub
                  </button>
                )}
              </div>
            )}

            {/* Divider */}
            {(config.providers.google || config.providers.github) && (config.providers.email || config.providers.phone || config.providers.username) && (
              <div className="relative my-6 animate-in fade-in">
                <div className="absolute inset-0 flex items-center"><span className="w-full border-t border-slate-200" /></div>
                <div className="relative flex justify-center text-sm"><span className="px-4 bg-white text-slate-400 font-medium">or</span></div>
              </div>
            )}

            {/* Native Form Fields */}
            <form className="space-y-4" onSubmit={(e) => e.preventDefault()}>
              
              {/* Extra Sign Up Fields */}
              {previewTab === 'signup' && config.collectFields.name && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Full Name</label>
                  <input type="text" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              {previewTab === 'signup' && config.collectFields.company && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Company / Organization</label>
                  <input type="text" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              {/* Core Identity Fields */}
              {config.providers.username && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Username</label>
                  <input type="text" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              {config.providers.email && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Email Address</label>
                  <input type="email" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              {config.providers.phone && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Phone Number</label>
                  <input type="tel" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              {/* Password field only shown if Email or Username is selected */}
              {(config.providers.email || config.providers.username) && (
                <div className="animate-in fade-in slide-in-from-top-2">
                  <label className="block text-sm font-semibold text-slate-700 mb-1">Password</label>
                  <input type="password" placeholder="••••••••" className="w-full p-2.5 bg-slate-50 border border-slate-300 rounded-lg focus:outline-none focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500" />
                </div>
              )}

              <button className="w-full py-3 bg-indigo-600 hover:bg-indigo-700 text-white font-bold rounded-lg transition-colors mt-2 shadow-md">
                {previewTab === 'signin' ? 'Sign In' : 'Create Account'}
              </button>
            </form>

            <div className="mt-6 text-center text-sm text-slate-500">
              {previewTab === 'signin' ? "Don't have an account? " : "Already have an account? "}
              <button onClick={() => setPreviewTab(previewTab === 'signin' ? 'signup' : 'signin')} className="text-indigo-600 font-bold hover:underline">
                {previewTab === 'signin' ? 'Sign up' : 'Sign in instead'}
              </button>
            </div>
          </div>
          
          <div className="bg-slate-50 border-t border-slate-200 p-4 text-center text-xs font-semibold text-slate-400 flex items-center justify-center gap-1">
            <Zap size={14} className="text-indigo-500"/> Secured by Identity Platform
          </div>
        </div>
      </div>
    </div>
  );
}

// UI Helper for Toggles
interface ToggleRowProps {
  label: string;
  active: boolean;
  onClick: () => void;
  icon?: React.ReactNode;
}

function ToggleRow({ label, active, onClick, icon }: ToggleRowProps) {
  return (
    <div 
      className="flex items-center justify-between p-3 rounded-lg border border-slate-800 bg-slate-900/50 cursor-pointer hover:bg-slate-800 transition-colors"
      onClick={onClick}
    >
      <div className="flex items-center text-sm font-medium text-slate-300">
        {icon && <span className="mr-2 text-slate-500">{icon}</span>}
        {label}
      </div>
      <div className={`w-10 h-5 rounded-full relative transition-colors duration-300 ${active ? 'bg-indigo-500' : 'bg-slate-700'}`}>
        <div className={`absolute top-1 w-3 h-3 rounded-full bg-white transition-all duration-300 shadow-sm ${active ? 'left-6' : 'left-1'}`}></div>
      </div>
    </div>
  );
}