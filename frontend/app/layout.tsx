import type { Metadata } from 'next';
import { Inter } from 'next/font/google';
import './globals.css';
import Navbar from '@/components/Navbar';

const inter = Inter({ subsets: ['latin'] });

export const metadata: Metadata = {
  title: 'Energy Monitor',
  description: 'Monitor your energy consumption in real-time',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" data-theme="light">
      <body className={inter.className}>
        <Navbar />
        <main className="min-h-screen">{children}</main>
        <footer className="footer footer-center p-4 bg-base-300 text-base-content">
          <aside>
            <p>Built with Next.js + Go + PostgreSQL + JWT</p>
          </aside>
        </footer>
      </body>
    </html>
  );
}
