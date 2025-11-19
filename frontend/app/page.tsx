import Link from 'next/link';

export default function Home() {
  return (
    <div className="container mx-auto px-4 py-16">
      <div className="hero min-h-[70vh]">
        <div className="hero-content text-center">
          <div className="max-w-3xl">
            <h1 className="text-6xl font-bold">Energy Monitoring System</h1>
            <p className="py-6 text-xl">
              Track your energy consumption in real-time with our modern monitoring platform.
              Built with Next.js, Go, PostgreSQL, and JWT authentication.
            </p>
            <div className="flex gap-4 justify-center">
              <Link href="/login" className="btn btn-primary btn-lg">
                Get Started
              </Link>
              <Link href="/register" className="btn btn-outline btn-lg">
                Register
              </Link>
            </div>
          </div>
        </div>
      </div>

      {/* Features Section */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mt-12">
        <div className="card bg-base-100 shadow-xl">
          <div className="card-body items-center text-center">
            <div className="text-5xl mb-4">⚡</div>
            <h2 className="card-title">Real-time Monitoring</h2>
            <p>Track your energy usage as it happens with live updates and insights.</p>
          </div>
        </div>

        <div className="card bg-base-100 shadow-xl">
          <div className="card-body items-center text-center">
            <div className="text-5xl mb-4">🔒</div>
            <h2 className="card-title">Secure & Private</h2>
            <p>JWT authentication ensures your data is safe and secure.</p>
          </div>
        </div>

        <div className="card bg-base-100 shadow-xl">
          <div className="card-body items-center text-center">
            <div className="text-5xl mb-4">📊</div>
            <h2 className="card-title">Detailed Analytics</h2>
            <p>Get insights into your energy consumption patterns and trends.</p>
          </div>
        </div>
      </div>

      {/* Tech Stack */}
      <div className="mt-16">
        <h2 className="text-3xl font-bold text-center mb-8">Built With Modern Tech</h2>
        <div className="flex flex-wrap justify-center gap-4">
          <div className="badge badge-lg badge-primary">Next.js 14</div>
          <div className="badge badge-lg badge-secondary">Go</div>
          <div className="badge badge-lg badge-accent">PostgreSQL</div>
          <div className="badge badge-lg badge-info">JWT</div>
          <div className="badge badge-lg badge-success">Tailwind CSS</div>
          <div className="badge badge-lg badge-warning">DaisyUI</div>
        </div>
      </div>
    </div>
  );
}
