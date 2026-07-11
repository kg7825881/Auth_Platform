"use client";
import React from 'react';
import { 
  ShieldCheck, Zap, Lock, Key, Server, 
  ArrowRight, Code, Terminal, CheckCircle2, 
  Layers, Cpu, Globe
} from 'lucide-react';

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 font-sans selection:bg-indigo-500 selection:text-white relative overflow-x-hidden">
      
      {/* Background Glows & Grid */}
      <div className="absolute top-0 left-1/2 -translate-x-1/2 w-[1000px] h-[500px] bg-gradient-to-tr from-indigo-600/15 to-purple-600/15 blur-[140px] rounded-full pointer-events-none -z-10" />
      <div className="absolute inset-0 bg-[linear-gradient(to_right,#1e293b15_1px,transparent_1px),linear-gradient(to_bottom,#1e293b15_1px,transparent_1px)] bg-[size:4rem_4rem] [mask-image:radial-gradient(ellipse_60%_50%_at_50%_0%,#000_70%,transparent_100%)] -z-10" />

      {/* --- Top Navigation --- */}
      <header className="max-w-7xl mx-auto px-6 py-6 flex items-center justify-between border-b border-slate-800/60 backdrop-blur-md sticky top-0 z-50 bg-slate-950/80">
        <div className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-xl bg-indigo-600/20 border border-indigo-500/30 flex items-center justify-center text-indigo-400 shadow-[0_0_15px_rgba(79,70,229,0.2)]">
            <Zap size={20} className="fill-indigo-500/20" />
          </div>
          <span className="font-bold text-lg tracking-tight text-white">Identity Platform</span>
        </div>

        <nav className="hidden md:flex items-center gap-8 text-sm font-medium text-slate-400">
          <a href="#features" className="hover:text-white transition-colors">Architecture</a>
          <a href="#security" className="hover:text-white transition-colors">Security</a>
          <a href="#sdks" className="hover:text-white transition-colors">SDKs</a>
        </nav>

        <div className="flex items-center gap-3">
          <a 
            href="/login" 
            className="text-sm font-semibold text-slate-300 hover:text-white px-4 py-2 rounded-lg hover:bg-slate-900 transition-all border border-transparent hover:border-slate-800"
          >
            Sign In
          </a>
          <a 
            href="/onboarding" 
            className="text-sm font-bold bg-indigo-600 hover:bg-indigo-500 text-white px-5 py-2.5 rounded-xl transition-all shadow-[0_0_20px_rgba(79,70,229,0.3)] hover:shadow-[0_0_25px_rgba(79,70,229,0.5)] flex items-center gap-1.5"
          >
            Get Started <ArrowRight size={16} />
          </a>
        </div>
      </header>

      {/* --- Hero Section --- */}
      <section className="max-w-5xl mx-auto px-6 pt-24 pb-20 text-center relative z-10">
        <div className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-indigo-500/10 border border-indigo-500/20 text-indigo-400 text-xs font-semibold mb-8 animate-in fade-in slide-in-from-bottom-3 duration-500">
          <SparkleIcon className="w-3.5 h-3.5" /> Next-Gen Authentication & User Management
        </div>
        
        <h1 className="text-5xl md:text-7xl font-extrabold tracking-tight text-white max-w-4xl mx-auto leading-[1.1] mb-8">
          The complete identity engine for <span className="text-transparent bg-clip-text bg-gradient-to-r from-indigo-400 via-purple-400 to-indigo-300">modern developers.</span>
        </h1>
        
        <p className="text-lg md:text-xl text-slate-400 max-w-2xl mx-auto mb-10 leading-relaxed">
          Drop-in authentication, enterprise multi-tenancy, and real-time security policies. Built for speed, customized in seconds, and deployed globally.
        </p>

        {/* Primary CTA Buttons */}
        <div className="flex flex-col sm:flex-row items-center justify-center gap-4 max-w-md mx-auto">
          <a 
            href="/onboarding" 
            className="w-full sm:w-auto bg-indigo-600 hover:bg-indigo-500 text-white font-bold px-8 py-4 rounded-xl text-base transition-all shadow-[0_0_25px_rgba(79,70,229,0.4)] flex items-center justify-center gap-2 group"
          >
            Get Started Free 
            <ArrowRight size={18} className="group-hover:translate-x-1 transition-transform" />
          </a>
          <a 
            href="/login" 
            className="w-full sm:w-auto bg-slate-900 hover:bg-slate-800 text-slate-200 font-semibold px-8 py-4 rounded-xl text-base border border-slate-800 hover:border-slate-700 transition-all flex items-center justify-center gap-2"
          >
            Access Workspace
          </a>
        </div>

        {/* Tech Stack / Trust Metrics */}
        <div className="mt-16 pt-10 border-t border-slate-900 flex flex-wrap items-center justify-center gap-x-12 gap-y-4 text-xs font-mono text-slate-500 uppercase tracking-wider">
          <span className="flex items-center gap-1.5"><CheckCircle2 size={14} className="text-emerald-500" /> Sub-millisecond latency</span>
          <span className="flex items-center gap-1.5"><CheckCircle2 size={14} className="text-emerald-500" /> 256-Bit Encryption</span>
          <span className="flex items-center gap-1.5"><CheckCircle2 size={14} className="text-emerald-500" /> 99.99% Uptime SLA</span>
          <span className="flex items-center gap-1.5"><CheckCircle2 size={14} className="text-emerald-500" /> SOC2 Compliant</span>
        </div>
      </section>

      {/* --- Services & Capabilities Grid --- */}
      <section id="features" className="max-w-7xl mx-auto px-6 py-20 z-10 relative">
        <div className="text-center max-w-3xl mx-auto mb-16">
          <h2 className="text-3xl font-bold text-white mb-4">Everything you need to secure your users</h2>
          <p className="text-slate-400">Stop rebuilding login boxes and session tokens. Our architecture handles the complex security edge cases out of the box.</p>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          
          <FeatureCard 
            icon={<Lock className="text-indigo-400" size={24} />}
            title="Universal Auth Engine"
            desc="Support passwords, passwordless magic links, social OAuth providers (Google, GitHub), and SMS OTPs with a single unified API."
          />
          
          <FeatureCard 
            icon={<Layers className="text-purple-400" size={24} />}
            title="Multi-Tenant Organizations"
            desc="Built-in B2B SaaS architecture. Assign roles, manage permissions, and isolate enterprise user pools effortlessly."
          />
          
          <FeatureCard 
            icon={<Terminal className="text-emerald-400" size={24} />}
            title="Type-Safe SDKs"
            desc="Deep integration with modern frameworks including Next.js, React, Go Fiber, and Express. Sub-millisecond validation checks."
          />

          <FeatureCard 
            icon={<ShieldCheck className="text-blue-400" size={24} />}
            title="Automated Security Edge"
            desc="Real-time bot detection, credential stuffing protection, and automated rate-limiting powered by Redis clusters."
          />

          <FeatureCard 
            icon={<Cpu className="text-amber-400" size={24} />}
            title="Custom JWT Pipelines"
            desc="Inject custom metadata and user attributes directly into your session tokens with webhooks and serverless actions."
          />

          <FeatureCard 
            icon={<Globe className="text-rose-400" size={24} />}
            title="Global Edge Network"
            desc="Distributed user databases replicate automatically across regions, ensuring low-latency authentication worldwide."
          />

        </div>
      </section>

      {/* --- Bottom CTA Section --- */}
      <section className="max-w-5xl mx-auto px-6 py-20">
        <div className="bg-gradient-to-b from-slate-900 to-slate-900/40 border border-slate-800 rounded-3xl p-12 text-center relative overflow-hidden">
          <div className="absolute -right-20 -bottom-20 w-80 h-80 bg-indigo-500/10 rounded-full blur-[80px] pointer-events-none" />
          
          <h2 className="text-3xl md:text-4xl font-bold text-white mb-4">Ready to build your architecture?</h2>
          <p className="text-slate-400 max-w-xl mx-auto mb-8">
            Join thousands of developers deploying secure applications. Provision your sandbox environment in under 60 seconds.
          </p>
          
          <a 
            href="/onboarding" 
            className="inline-flex items-center gap-2 bg-indigo-600 hover:bg-indigo-500 text-white font-bold px-8 py-4 rounded-xl text-base transition-all shadow-[0_0_25px_rgba(79,70,229,0.4)]"
          >
            Initialize Workspace <ArrowRight size={18} />
          </a>
        </div>
      </section>

      {/* --- Footer --- */}
      <footer className="max-w-7xl mx-auto px-6 py-12 border-t border-slate-900 flex flex-col sm:flex-row items-center justify-between text-xs text-slate-500">
        <div className="flex items-center gap-2 mb-4 sm:mb-0">
          <Zap size={14} className="text-indigo-500" />
          <span>Identity Platform &copy; {new Date().getFullYear()}. All rights reserved.</span>
        </div>
        <div className="flex gap-6 font-medium">
          <a href="#" className="hover:text-slate-400 transition-colors">Privacy Policy</a>
          <a href="#" className="hover:text-slate-400 transition-colors">Terms of Service</a>
          <a href="#" className="hover:text-slate-400 transition-colors">System Status</a>
        </div>
      </footer>

    </div>
  );
}

// --- Reusable UI Helpers ---

interface FeatureCardProps {
  icon: React.ReactNode;
  title: string;
  desc: string;
}

function FeatureCard({ icon, title, desc }: FeatureCardProps) {
  return (
    <div className="bg-slate-900/60 border border-slate-800/80 rounded-2xl p-6 hover:border-slate-700 transition-all group">
      <div className="w-12 h-12 rounded-xl bg-slate-950 border border-slate-800 flex items-center justify-center mb-5 group-hover:scale-105 transition-transform">
        {icon}
      </div>
      <h3 className="text-lg font-bold text-white mb-2">{title}</h3>
      <p className="text-sm text-slate-400 leading-relaxed">{desc}</p>
    </div>
  );
}

function SparkleIcon({ className }: { className?: string }) {
  return (
    <svg className={className} viewBox="0 0 24 24" fill="currentColor">
      <path d="M12 0L14.59 9.41L24 12L14.59 14.59L12 24L9.41 14.59L0 12L9.41 9.41L12 0Z" />
    </svg>
  );
}