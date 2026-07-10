export default function UnauthorizedPage() {
    return (
      <div className="flex flex-col items-center justify-center min-h-screen bg-slate-950 text-white">
        <h1 className="text-4xl font-bold mb-4">403 - Access Denied</h1>
        <p className="text-gray-400 mb-6">
          You do not have the required permissions to view this dashboard.
        </p>
        <a 
          href="/dashboard" 
          className="px-4 py-2 bg-indigo-600 rounded hover:bg-indigo-700"
        >
          Return to Dashboard
        </a>
      </div>
    ); // 🎯 THIS CLOSING PARENTHESIS WAS MISSING IN YOUR FILE
  }