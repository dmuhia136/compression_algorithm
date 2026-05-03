'use client';

import React, { useState, useEffect, useRef } from 'react';
import { 
  LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, AreaChart, Area 
} from 'recharts';
import { PipelineTelemetry } from '../types/telemetry';

export default function CompressionDashboard() {
  const [isConnected, setIsConnected] = useState(false);
  const [metrics, setMetrics] = useState<PipelineTelemetry[]>([]);
  const [isUploading, setIsUploading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const ws = new WebSocket('ws://localhost:8082/telemetry');
    ws.onopen = () => setIsConnected(true);
    ws.onclose = () => setIsConnected(false);
    ws.onmessage = (event) => {
      const data: PipelineTelemetry = JSON.parse(event.data);
      setMetrics((prev) => {
        const newMetrics = [...prev, data];
        return newMetrics.length > 60 ? newMetrics.slice(1) : newMetrics;
      });
    };
    wsRef.current = ws;
    return () => ws.close();
  }, []);

  // --- NEW: File Upload Logic ---
  const handleFileUpload = async (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;

    setIsUploading(true);
    const formData = new FormData();
    formData.append('file', file);

    try {
      const response = await fetch('http://localhost:8082/compress', {
        method: 'POST',
        body: formData,
      });

      if (!response.ok) {
        console.error('Compression failed:', await response.text());
      }
    } catch (error) {
      console.error('Network error:', error);
    } finally {
      setIsUploading(false);
      // Reset input so you can upload the same file again if needed
      if (fileInputRef.current) fileInputRef.current.value = ''; 
    }
  };

  const latest = metrics[metrics.length - 1] || null;
  const compressionRatio = latest && latest.compressedSize > 0
    ? (latest.originalSize / latest.compressedSize).toFixed(2) 
    : '1.00';

  return (
    <div className="min-h-screen bg-slate-950 text-slate-200 p-8 font-mono selection:bg-emerald-500/30">
      <header className="mb-8 flex justify-between items-center border-b border-slate-800 pb-4">
        <div>
          <h1 className="text-3xl font-bold text-emerald-400">Chiral Pipeline Harness</h1>
          <p className="text-slate-400 text-sm mt-1">SA-IS BWT • MTF • tANS Engine</p>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-sm text-slate-400">Engine Status:</span>
          <div className={`px-4 py-1.5 rounded-md text-xs font-bold tracking-widest ${isConnected ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' : 'bg-red-500/10 text-red-400 border border-red-500/20'}`}>
            {isConnected ? 'CONNECTED' : 'DISCONNECTED'}
          </div>
        </div>
      </header>

      {/* Top Level Stats */}
      <div className="grid grid-cols-4 gap-4 mb-6">
        <StatCard title="Compression Ratio" value={`${compressionRatio}x`} />
        <StatCard title="Throughput" value={latest ? `${latest.throughputMBps.toFixed(2)} MB/s` : '0.00 MB/s'} />
        <StatCard title="Current Target" value={latest ? latest.filename : 'Waiting...'} />
        <StatCard title="Go Heap Used" value={latest ? `${latest.memoryAllocMB.toFixed(2)} MB` : '0.00 MB'} />
      </div>

      {/* NEW: Upload Zone */}
      <div className="mb-8">
        <input 
          type="file" 
          ref={fileInputRef} 
          onChange={handleFileUpload} 
          className="hidden" 
        />
        <button 
          onClick={() => fileInputRef.current?.click()}
          disabled={isUploading || !isConnected}
          className={`w-full py-6 rounded-xl border-2 border-dashed flex flex-col items-center justify-center transition-all ${
            isUploading 
              ? 'border-emerald-500/50 bg-emerald-500/5 cursor-wait' 
              : 'border-slate-700 bg-slate-900 hover:border-emerald-500 hover:bg-slate-800 cursor-pointer'
          } ${!isConnected && 'opacity-50 cursor-not-allowed'}`}
        >
          {isUploading ? (
             <span className="text-emerald-400 font-bold tracking-widest animate-pulse">ENGINE COMPRESSING...</span>
          ) : (
            <>
              <span className="text-lg font-semibold text-slate-300">Deploy Payload to Pipeline</span>
              <span className="text-sm text-slate-500 mt-1">Click to select a file (Max 32MB for stream test)</span>
            </>
          )}
        </button>
      </div>

      {/* Telemetry Charts */}
      <div className="grid grid-cols-2 gap-8">
        <div className="bg-slate-900 border border-slate-800 rounded-xl p-5 shadow-lg">
          <h3 className="text-sm text-slate-400 mb-6 uppercase tracking-wider font-semibold">Throughput Volatility (MB/s)</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={metrics}>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" vertical={false} />
                <XAxis dataKey="timestamp" tick={false} axisLine={false} />
                <YAxis stroke="#64748b" axisLine={false} tickLine={false} />
                <Tooltip contentStyle={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: '8px' }} />
                <Area type="monotone" dataKey="throughputMBps" stroke="#34d399" strokeWidth={2} fill="#059669" fillOpacity={0.1} isAnimationActive={false} />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="bg-slate-900 border border-slate-800 rounded-xl p-5 shadow-lg">
          <h3 className="text-sm text-slate-400 mb-6 uppercase tracking-wider font-semibold">Zero-Alloc Validation (Heap MB)</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={metrics}>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" vertical={false} />
                <XAxis dataKey="timestamp" tick={false} axisLine={false} />
                <YAxis stroke="#64748b" axisLine={false} tickLine={false} domain={[0, 'dataMax + 2']} />
                <Tooltip contentStyle={{ backgroundColor: '#0f172a', border: '1px solid #1e293b', borderRadius: '8px' }} />
                <Line type="stepAfter" dataKey="memoryAllocMB" stroke="#818cf8" strokeWidth={2} dot={false} isAnimationActive={false} />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>
    </div>
  );
}

function StatCard({ title, value }: { title: string, value: string }) {
  return (
    <div className="bg-slate-900 border border-slate-800 p-5 rounded-xl shadow-lg">
      <h4 className="text-xs text-slate-500 uppercase tracking-widest font-semibold">{title}</h4>
      <p className="text-3xl font-light mt-3 text-slate-100 truncate">{value}</p>
    </div>
  );
}