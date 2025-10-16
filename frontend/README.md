# Kitly Frontend

A modern URL shortener frontend built with React, TypeScript, and Tailwind CSS - similar to bit.ly's UI/UX.

## Features

- 🔐 **Authentication** - Login and Register pages with form validation
- 📊 **Dashboard** - Create, manage, and track shortened URLs
- 📈 **Analytics** - Visualize link performance with charts
- ⚙️ **Settings** - Manage profile, account, notifications, and appearance
- 📱 **Responsive Design** - Mobile-first design that works on all devices
- 🎨 **Modern UI** - Clean, professional interface inspired by bit.ly
- 🚀 **Fast** - Built with Vite for lightning-fast development

## Tech Stack

- **React 19** - UI library
- **TypeScript** - Type safety
- **Tailwind CSS 4** - Styling
- **React Router** - Client-side routing
- **Axios** - HTTP client
- **Recharts** - Data visualization
- **Lucide React** - Icon library
- **Vite** - Build tool

## Project Structure

```
frontend/
├── src/
│   ├── components/     # Reusable components
│   │   └── Layout.tsx  # Main layout with sidebar
│   ├── contexts/       # React contexts
│   │   └── AuthContext.tsx  # Authentication state
│   ├── pages/          # Page components
│   │   ├── Login.tsx
│   │   ├── Register.tsx
│   │   ├── Dashboard.tsx
│   │   ├── Analytics.tsx
│   │   └── Settings.tsx
│   ├── services/       # API services
│   │   └── api.ts      # Axios instance and URL service
│   ├── types/          # TypeScript types
│   │   └── index.ts    # Shared interfaces
│   ├── App.tsx         # Main app with routing
│   ├── main.tsx        # Entry point
│   └── index.css       # Global styles
├── .env.example        # Environment variables template
└── package.json
```

## Installation

1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   ```

3. Create `.env` file:
   ```bash
   cp .env.example .env
   ```

4. Update `.env` with your configuration:
   ```env
   VITE_API_URL=http://localhost:8080
   ```

## Running the Application

### Development Mode
```bash
npm run dev
```

The app will run on `http://localhost:5173`

### Production Build
```bash
npm run build
npm run preview
```

## Features Overview

### Authentication
- **Login Page** - Email/password authentication with remember me
- **Register Page** - User registration with password confirmation
- **Protected Routes** - Automatic redirect based on auth status
- **Mock Auth** - Currently uses localStorage for demo (connect to real API)

### Dashboard
- **URL Creation** - Create short URLs with optional custom aliases and expiration
- **URL Management** - View, copy, visit, and delete shortened URLs
- **Search & Filter** - Quickly find URLs
- **Real-time Stats** - Total links, clicks, and averages
- **Notifications** - Success/error feedback for all actions

### Analytics
- **Key Metrics** - Total links, clicks, averages, and trends
- **Click Trends Chart** - Line chart showing daily click patterns
- **Link Engagement** - Pie chart showing active vs inactive links
- **Top Performing Links** - Leaderboard of most-clicked URLs
- **Time Range Filter** - View data for 7d, 30d, or all time

### Settings
- **Profile** - Update name, email, and bio
- **Account** - Change password securely
- **Notifications** - Configure email and click notifications
- **Appearance** - Choose theme and accent color (UI ready)

## API Integration

The frontend is configured to connect to the backend API. Update the `VITE_API_URL` in `.env` to point to your backend server.

### API Service (`src/services/api.ts`)
- Axios instance with interceptors
- Automatic token attachment
- Error handling and 401 redirects
- URL service methods:
  - `createURL()` - Create short URL
  - `getAllURLs()` - Get all URLs
  - `getURLStats()` - Get URL statistics
  - `deleteURL()` - Delete URL

## Connecting to Backend

1. Make sure the backend is running on `http://localhost:8080`
2. Update `.env` if using a different URL
3. The API service will automatically:
   - Add auth tokens to requests
   - Handle CORS
   - Redirect to login on 401 errors

## UI/UX Highlights

### Design System
- **Colors**: Indigo primary, semantic colors for states
- **Typography**: System fonts with clear hierarchy
- **Spacing**: Consistent 8px grid system
- **Borders**: Rounded corners for modern look
- **Shadows**: Subtle elevation for depth

### Responsive Design
- **Mobile**: Hamburger menu, stacked layout
- **Tablet**: Collapsible sidebar
- **Desktop**: Fixed sidebar, multi-column grids

### Interactions
- **Loading States**: Spinners and skeleton screens
- **Hover Effects**: Smooth transitions on interactive elements
- **Notifications**: Toast-style success/error messages
- **Form Validation**: Real-time feedback

## Development

### Available Scripts
- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build
- `npm run lint` - Run ESLint

### Code Style
- TypeScript strict mode enabled
- ESLint for code quality
- Consistent import ordering
- Component-first architecture

## Browser Support

- Chrome/Edge (last 2 versions)
- Firefox (last 2 versions)
- Safari (last 2 versions)
- Mobile browsers (iOS Safari, Chrome)

## Screenshots

### Login Page
Clean, modern authentication with demo credentials support.

### Dashboard
- Create short URLs with custom aliases
- Real-time statistics
- Search and filter functionality
- Copy, visit, and delete actions

### Analytics
- Interactive charts showing click trends
- Pie chart for link engagement
- Top performing links leaderboard
- Time range filters

### Settings
- Profile management
- Password change
- Notification preferences
- Theme customization (UI ready)

## License

MIT
