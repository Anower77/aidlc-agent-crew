import type { MetadataRoute } from "next"

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "Your Shop",
    short_name: "Your Shop",
    start_url: "/",
    display: "standalone",
    background_color: "#F6F1E7",
    theme_color: "#0E6B45",
    icons: [
      { src: "/icon-192.png", sizes: "192x192", type: "image/png" },
      { src: "/icon-512.png", sizes: "512x512", type: "image/png" },
    ],
  }
}
