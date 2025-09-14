# 🛠️ Development Guide

## Getting Started

### 1. Environment Setup

1. **Install Dependencies**
   ```bash
   # Frontend
   cd frontend && npm install
   
   # Backend (after Go is updated)
   cd backend && go mod tidy
   
   # Python Service
   cd python-service && pip install -r requirements.txt
   ```

2. **Configure Environment**
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

### 2. Database Setup

1. **Start PostgreSQL and Redis**
   ```bash
   docker-compose up postgres redis -d
   ```

2. **Create Database Schema**
   ```bash
   # TODO: Add database migration scripts
   ```

### 3. Development Workflow

#### Frontend Development
```bash
cd frontend
npm run dev
# Runs on http://localhost:3000
```

#### Backend Development
```bash
cd backend
go run cmd/server/main.go
# Runs on http://localhost:8080
```

#### Python Service Development
```bash
cd python-service
python app.py
# Runs on http://localhost:5000
```

## 🏗️ Architecture Overview

### Frontend Architecture
- **App Router**: Next.js 14 app directory structure
- **Component Library**: Reusable UI components with Radix UI
- **State Management**: React Context + useReducer for global state
- **Data Fetching**: SWR for client-side data fetching
- **Styling**: TailwindCSS with custom theme system

### Backend Architecture
- **HTTP Server**: Gin framework with middleware
- **Data Layer**: Repository pattern with SQL database
- **Caching**: Redis for performance optimization
- **API Design**: RESTful endpoints with JSON responses

### Data Flow
1. **Python Service** fetches data from FastF1
2. **Go Backend** processes and caches data
3. **Next.js Frontend** consumes API and renders UI
4. **Real-time Updates** via WebSocket connections

## 🎨 UI/UX Guidelines

### Design System
- **Colors**: F1 team colors with weather-adaptive themes
- **Typography**: Inter font family for readability
- **Spacing**: 4px base unit with Tailwind spacing scale
- **Components**: Consistent with Radix UI patterns

### Responsive Design
- **Mobile First**: Design for mobile, enhance for desktop
- **Breakpoints**: sm (640px), md (768px), lg (1024px), xl (1280px)
- **Navigation**: Collapsible sidebar for mobile

### Accessibility
- **WCAG 2.1 AA** compliance
- **Keyboard Navigation** support
- **Screen Reader** compatibility
- **Color Contrast** ratios

## 🧪 Testing Strategy

### Frontend Testing
- **Unit Tests**: Jest + React Testing Library
- **Integration Tests**: Cypress for E2E testing
- **Visual Regression**: Chromatic for component testing

### Backend Testing
- **Unit Tests**: Go testing package
- **Integration Tests**: Testcontainers for database testing
- **API Tests**: HTTP testing with Gin test utilities

### Python Service Testing
- **Unit Tests**: pytest framework
- **Data Tests**: FastF1 data validation
- **Integration Tests**: Flask test client

## 📊 Performance Optimization

### Frontend Performance
- **Code Splitting**: Dynamic imports for route-based splitting
- **Image Optimization**: Next.js Image component
- **Bundle Analysis**: Webpack Bundle Analyzer
- **Caching**: Service Worker for offline support

### Backend Performance
- **Database Indexing**: Optimized queries
- **Redis Caching**: 5-minute TTL for race data
- **Connection Pooling**: Database connection management
- **Response Compression**: Gzip compression

### Real-time Performance
- **WebSocket Optimization**: Efficient message batching
- **Data Throttling**: Rate limiting for updates
- **Memory Management**: Proper cleanup of connections

## 🔧 Development Tools

### Code Quality
- **ESLint**: JavaScript/TypeScript linting
- **Prettier**: Code formatting
- **Husky**: Git hooks for quality checks
- **lint-staged**: Pre-commit linting

### Debugging
- **Frontend**: React Developer Tools, Next.js debugging
- **Backend**: Go debugging with Delve
- **Database**: pgAdmin for PostgreSQL management
- **Redis**: RedisInsight for cache inspection

### Monitoring
- **Logging**: Structured logging with logrus
- **Metrics**: Prometheus metrics collection
- **Health Checks**: Kubernetes-ready health endpoints
- **Error Tracking**: Sentry integration (optional)

## 🚀 Deployment

### Development Deployment
```bash
# Local development
docker-compose up

# With hot reload
docker-compose -f docker-compose.dev.yml up
```

### Production Deployment
```bash
# Build production images
docker-compose -f docker-compose.prod.yml build

# Deploy to production
docker-compose -f docker-compose.prod.yml up -d
```

### Environment Configuration
- **Development**: Local development with hot reload
- **Staging**: Production-like environment for testing
- **Production**: Optimized for performance and security

## 📝 Code Standards

### Git Workflow
1. **Feature Branches**: Create branch from main
2. **Commit Messages**: Conventional commits format
3. **Pull Requests**: Required for all changes
4. **Code Review**: At least one approval required

### Code Style
- **TypeScript**: Strict mode enabled
- **Go**: gofmt and go vet compliance
- **Python**: PEP 8 style guide
- **Documentation**: JSDoc for functions, Go doc for packages

## 🐛 Troubleshooting

### Common Issues

1. **Port Conflicts**
   ```bash
   # Check port usage
   lsof -i :3000
   lsof -i :8080
   lsof -i :5000
   ```

2. **Database Connection**
   ```bash
   # Check PostgreSQL status
   docker-compose ps postgres
   
   # Check Redis status
   docker-compose ps redis
   ```

3. **Dependency Issues**
   ```bash
   # Clear node modules
   rm -rf frontend/node_modules
   npm install
   
   # Clear Go modules
   go clean -modcache
   go mod tidy
   ```

### Debug Mode
- **Frontend**: `NODE_ENV=development`
- **Backend**: `GIN_MODE=debug`
- **Python**: `FLASK_ENV=development`

## 📚 Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Gin Framework Guide](https://gin-gonic.com/docs/)
- [FastF1 Documentation](https://theoehrly.github.io/Fast-F1/)
- [TailwindCSS Guide](https://tailwindcss.com/docs)
- [F1 Data API](https://ergast.com/mrd/)

---

**Happy Coding! 🏁**
