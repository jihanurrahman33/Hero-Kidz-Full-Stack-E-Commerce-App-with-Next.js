# Hero Kidz 🧸 

![Hero Kidz Banner](https://i.ibb.co.com/6c4wD9r9/Screenshot-2025-02-19-140656.png)

🔗 **Live Demo:** [https://hero-kidz-orpin.vercel.app/](https://hero-kidz-orpin.vercel.app/)

A modern, full-stack single-vendor e-commerce platform dedicated to children's educational toys and products. Built for speed, delightful user experiences, and seamless administration using the latest Next.js App Router features.

## ✨ Key Features

- 🛍️ **Dynamic Product Catalog**: Browse products with instant skeleton loading states and advanced categorization.
- 🔐 **Robust Authentication**: Secure sign-in/up via Credentials and Google OAuth powered by NextAuth.
- 🛒 **Streamlined Cart & Checkout**: Protected checkout flows using Next.js Middleware and Server Actions.
- 📬 **Automated Email Receipts**: Nodemailer integration sends instant HTML invoice emails upon confident order placement.
- 📊 **Dedicated Admin Dashboard**: A protected admin panel for visualizing metrics and managing products, orders, and users.
- ⚡ **High Performance & SEO**: Leverages React Server Components (RSC) and built-in Next.js metadata optimization.
- 🎨 **Beautiful UI/UX**: Designed with a soft, engaging, borderless aesthetic utilizing Tailwind CSS v4 and DaisyUI.

## 🛠️ Tech Stack

- **Framework**: [Next.js 16 (App Router)](https://nextjs.org/) + [React 19](https://react.dev/)
- **Database**: [MongoDB](https://www.mongodb.com/) (Official Node Driver)
- **Authentication**: [NextAuth.js (v4)](https://next-auth.js.org/)
- **Styling**: [Tailwind CSS v4](https://tailwindcss.com/) + [DaisyUI](https://daisyui.com/)
- **Icons**: [React Icons](https://react-icons.github.io/react-icons/)
- **Alerts**: [SweetAlert2](https://sweetalert2.github.io/)
- **Email**: [Nodemailer](https://nodemailer.com/)

---

## 🆕 What's New in Next.js 16.5 (Learning Guide)

This project was upgraded from Next.js 16.1.1 to 16.5.0. Each item below shows where to look in the code. See the [release post](https://nextjs.org/blog/next-16-5) and the docs bundled in `node_modules/next/dist/docs/`. Some features used here, such as Cache Components and `navigation()`, arrived before 16.5 and are included because the 16.5 features build on them.

### 1. Go Route Handlers (experimental)
- **Config:** `experimental.goRoutes: true`
- **Code:** `src/app/api/products/[id]/similar/route.go`, with logic in `internal/recommend` and `internal/db`
- **Learn:** A `route.go` file uses `package route` and standard `net/http` functions named after HTTP methods. `r.PathValue("id")` reads dynamic segments.
- **Try:** `GET /api/products/<product-id>/similar`
- **Limits:** Requires Turbopack. The docs advise against production use.

### 2. Cache Components and `'use cache: remote'`
- **Config:** `cacheComponents: true`
- **Code:** `src/features/products/actions/product.actions.js`
- **Learn:** Categories, featured products and single products are cached with `cacheLife("hours")` and `cacheTag("products")`. Admin add, edit and delete call `updateTag("products")` so changes show immediately. Search results stay uncached and call `connection()` in `ProductGrid.jsx`.
- **Stricter rendering:** Reading the clock, random numbers or the URL during prerender needs a cache or a `<Suspense>` boundary. See `Footer.jsx`, `layout.jsx` and `dashboard/orders/loading.jsx`.
- **Cross-deployment reuse:** The 16.5 post says remote cache entries are reused across deployments when code and env values are unchanged. The bundled `use cache: remote` docs say they are not, so verify on your host. Direct database edits show up only after the cache expires.

### 3. `navigation()` and `<Link prefetch="navigation">`
- **Config:** `partialPrefetching: true`
- **Code:** `src/app/blog/[id]/page.jsx`
- **Learn:** `await navigation()` keeps content out of ordinary prefetches. `prefetch="navigation"` opts a likely next click back in.

### 4. Request Insights (experimental, dev only)
- **Config:** `experimental.requestInsights: true`
- **Try:** Run `npm run dev` and open **Request Insights** in the Next.js dev tools, or run `npx next experimental-request-insights list`.

### 5. Image optimization safe mode (experimental)
- **Config:** `experimental.imgOptSafeMode: true`
- **Learn:** Uses memory-safe decoders in isolated processes. Linux adds seccomp sandboxing. Hosts with their own image optimizer, such as Vercel, may ignore it.

### 6. Bundle analysis during build
- **Try:** `npm run analyze`, then inspect `.next/diagnostics/analyze`.

### 7. Agent-assisted upgrades
- **Config:** `experimental.agentUpgrade: "latest"` enables upgrade reminders. `next dev` writes `AGENTS.md`.
- **Try:** `npm run upgrade:agent` hands an upgrade task to a coding agent.
- **Scheduled upgrades (not set up yet):** `npm run upgrade:ci` is interactive and opens a PR adding a GitHub Actions workflow. It needs the repository secrets `NEXT_UPGRADE_AGENT_CREDENTIAL` and `NEXT_UPGRADE_PUBLISH_TOKEN`.

### 8. Automatic with the upgrade
- Faster Turbopack builds and automatic Turbopack disk cache cleanup. No code changes.

### Not enabled
- **Go version of `next start`** (`--experimental-new-server`): the 16.5.0 package has no Switchyard binary for macOS arm64.
- **`proxy.go`:** `src/proxy.js` stays in JavaScript because moving it means re-implementing NextAuth session verification in Go.

### ⚠️ Deployment
Go route support on Vercel is not confirmed by the docs. Check a preview deployment before merging to production. `next build` also needs a reachable `MONGODB_URI`.

---

## 🚀 Quick Start Guide

### Prerequisites
Make sure you have Node.js (v20.9 or above) and Go (v1.27.3 or above) installed.

The `/api/products/[id]/similar` endpoint is a Go Route Handler (`route.go`), an experimental Next.js 16.5 feature.

### 1. Clone & Install
Clone the repository and install dependency packages:
```bash
npm install
go mod download
```

### 2. Environment Variables
Create a `.env.local` file in the root of your project and configure the following variables:

```env
# Database
MONGODB_URI="your_mongodb_connection_string"
DBNAME="hero_kidz_db"

# Authentication (NextAuth)
NEXTAUTH_URL="http://localhost:3000"
NEXTAUTH_SECRET="your_generated_secret_string" # Generate using: openssl rand -base64 32

# Google OAuth (Optional, for Google Login)
GOOGLE_CLIENT_ID="your_google_client_id"
GOOGLE_CLIENT_SECRET="your_google_client_secret"

# Email Configuration (Nodemailer via Gmail app passwords)
EMAIL_USER="your_email@gmail.com"
EMAIL_PASS="your_gmail_app_password"
```

### 3. Run the Development Server
```bash
npm run dev
```
Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

---

## 💻 Available Scripts

- `npm run dev` — Starts the development server with hot-reloading.
- `npm run build` — Creates an optimized production build of the application.
- `npm start` — Runs the compiled production server.
- `npm run lint` — Runs ESLint to find and fix styling/code issues.
- `npm run test:go` — Runs the Go tests. Use `go mod tidy -e`, since plain `tidy` rejects the `[id]` route folder.
- `npm run analyze` — Builds with bundle analysis.
- `npm run upgrade:agent` / `npm run upgrade:ci` — Next.js upgrade tooling (see above).

## 📁 Architecture Overview

Here are some key paths within the `src` directory to help you navigate the codebase:

- **`src/app/`**: Next.js App Router definitions.
  - `(auth)`: Login & Register layouts/pages.
  - `dashboard`: Protected Admin layout and pages.
  - `products`: Product listing and dynamic dynamic details `[id]` routing.
- **`src/features/`**: Domain-driven feature slicing (e.g., `admin`, `auth`, `cart`, `checkout`, `products`). Each contains its own specific Actions, Components, and Hooks. 
- **`src/components/`**: Reusable shared UI layout components (Navbar, Footers, Loaders).
- **`src/lib/`**: Core utilities, including `dbConnect.js`, `authOptions.js`, and `sendEmail.js`.

## 🔒 Security & Middleware

Protected routes—including `/cart`, `/checkout`, `/profile`, and `/dashboard`—are strictly guarded by the root `middleware.js` using NextAuth JWT tokens ensuring unauthenticated users are seamlessly redirected to the login flow. Role-based access control (RBAC) securely restricts the `dashboard` to `admin` accounts.

## 📜 License

Project assets, design, and specific code implementations are proprietary properties of **Hero Kidz**. Open-source dependencies are subject to their respective licenses.
