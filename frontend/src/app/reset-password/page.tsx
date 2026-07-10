"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";

export default function ResetPassword() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [error, setError] = useState("");

  const handleReset = async (e: React.FormEvent) => {
    e.preventDefault();
    const res = await fetch("http://localhost:8000/api/v1/auth/reset-password", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, code, new_password: newPassword }),
    });

    if (res.ok) {
      router.push("/login?message=Password updated successfully");
    } else {
      const data = await res.json();
      setError(data.error);
    }
  };

  return (
    <div className="flex flex-col items-center justify-center min-h-screen bg-slate-950 text-white">
      <form onSubmit={handleReset} className="p-8 bg-slate-900 rounded-xl border border-slate-800 w-96">
        <h2 className="text-xl font-bold mb-4">Set New Password</h2>
        <input
          type="email"
          placeholder="Confirm Email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          className="w-full p-2 mb-2 bg-slate-800 rounded border border-slate-700"
          required
        />
        <input
          type="text"
          placeholder="Reset Code from Email"
          value={code}
          onChange={(e) => setCode(e.target.value)}
          className="w-full p-2 mb-2 bg-slate-800 rounded border border-slate-700"
          required
        />
        <input
          type="password"
          placeholder="New Password"
          value={newPassword}
          onChange={(e) => setNewPassword(e.target.value)}
          className="w-full p-2 mb-4 bg-slate-800 rounded border border-slate-700"
          required
        />
        <button type="submit" className="w-full bg-green-600 p-2 rounded hover:bg-green-700">
          Update Password
        </button>
        {error && <p className="mt-4 text-sm text-red-400">{error}</p>}
      </form>
    </div>
  );
}