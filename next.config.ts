import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  allowedDevOrigins: ['127.0.0.1', 'localhost'],
  // This silences the workspace warning too
  experimental: {
    turbopack: {
      root: '.', 
    },
  },
};

export default nextConfig;
