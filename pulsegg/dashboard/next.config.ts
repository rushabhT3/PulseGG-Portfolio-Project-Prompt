import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  reactStrictMode: true,
  async rewrites() {
    return [
      {
        source: "/api/graphql",
        destination: "http://localhost:8080/graphql",
      },
    ];
  },
};

export default nextConfig;
