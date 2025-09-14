export default function Home() {
  return (
    <main className="flex min-h-screen flex-col items-center justify-center p-24">
      <div className="z-10 max-w-5xl w-full items-center justify-between font-mono text-sm lg:flex">
        <h1 className="text-4xl font-bold text-center mb-8">
          🏁 Formula 1 Dashboard
        </h1>
      </div>
      
      <div className="relative flex place-items-center">
        <div className="text-center">
          <h2 className="text-2xl font-semibold mb-4">
            Welcome to the F1 Dashboard
          </h2>
          <p className="text-gray-600 dark:text-gray-400 mb-8">
            Real-time Formula 1 race data visualization and analytics
          </p>
          
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mt-8">
            <div className="p-6 bg-white dark:bg-gray-800 rounded-lg shadow-md">
              <h3 className="text-lg font-semibold mb-2">🏁 Race Overview</h3>
              <p className="text-gray-600 dark:text-gray-400">
                Live race data, weather conditions, and session information
              </p>
            </div>
            
            <div className="p-6 bg-white dark:bg-gray-800 rounded-lg shadow-md">
              <h3 className="text-lg font-semibold mb-2">📊 Analytics</h3>
              <p className="text-gray-600 dark:text-gray-400">
                Interactive charts, lap times, and telemetry data
              </p>
            </div>
            
            <div className="p-6 bg-white dark:bg-gray-800 rounded-lg shadow-md">
              <h3 className="text-lg font-semibold mb-2">🏆 Standings</h3>
              <p className="text-gray-600 dark:text-gray-400">
                Driver and constructor standings with team branding
              </p>
            </div>
          </div>
          
          <div className="mt-8 text-sm text-gray-500">
            <p>🚧 Development in progress - Backend API integration coming soon</p>
          </div>
        </div>
      </div>
    </main>
  )
}