# GitHub Setup Guide - Nephro-Detect

## 📋 Prerequisites

1. **Git Installed**
   - Download from: https://git-scm.com/downloads
   - Verify: `git --version`

2. **GitHub Account**
   - Sign up at: https://github.com

3. **GitHub CLI (Optional but Recommended)**
   - Download from: https://cli.github.com/
   - Install and authenticate: `gh auth login`

---

## 🚀 Step-by-Step Setup

### Step 1: Initialize Git Repository

**Option A: Using Script (Recommended)**
```batch
setup-github.bat
```

**Option B: Manual Commands**
```bash
# Navigate to project directory
cd c:\Users\Indah Mahayoni\skripsi-model-chipAI

# Initialize Git repository
git init

# Configure Git user
git config user.name "I Nyoman Parta Yasa"
git config user.email "your.email@example.com"

# Stage all files
git add .

# Create initial commit
git commit -m "feat: Initial release of Nephro-Detect system

- Implemented Clean Architecture with Golang
- Added image processing (homomorphic filtering, color correction)
- Implemented RGB to CIELAB conversion for colorimetry
- Added polynomial regression for calcium concentration calculation
- Implemented JWT RSA-256 authentication
- Added AES-256 encryption for sensitive data
- Created PostgreSQL schema with audit trail
- Added Docker and CI/CD configuration
- Target accuracy: 99% clinical accuracy"

# Rename branch to main
git branch -M main
```

---

### Step 2: Create GitHub Repository

1. **Go to GitHub**
   - Visit: https://github.com/new

2. **Fill Repository Details**
   ```
   Repository name: skripsi-model-chipAI
   Description: Sistem Deteksi Dini Batu Ginjal (Nefrolitiasis) Berbasis μPADs
   Visibility: Public (or Private for sensitive research)
   
   ⚠️ DO NOT check:
   - [ ] Add a README file
   - [ ] Add .gitignore
   - [ ] Choose a license
   
   (We already have these files)
   ```

3. **Click "Create repository"**

---

### Step 3: Link Local Repository to GitHub

```bash
# Add GitHub as remote origin
git remote add origin https://github.com/YOUR_USERNAME/skripsi-model-chipAI.git

# Verify remote
git remote -v

# Push to GitHub
git push -u origin main
```

**If you get authentication error:**

**Option A: Using HTTPS (with Personal Access Token)**
```bash
# Generate token at: https://github.com/settings/tokens
# Scopes needed: repo, workflow

# Then push with token
git push https://YOUR_USERNAME:YOUR_TOKEN@github.com/YOUR_USERNAME/skripsi-model-chipAI.git main
```

**Option B: Using SSH (Recommended)**
```bash
# Generate SSH key
ssh-keygen -t ed25519 -C "your.email@example.com"

# Add SSH key to GitHub
# 1. Copy public key: cat ~/.ssh/id_ed25519.pub
# 2. Go to: https://github.com/settings/keys
# 3. Click "New SSH key" and paste

# Change remote to SSH
git remote set-url origin git@github.com:YOUR_USERNAME/skripsi-model-chipAI.git

# Push
git push -u origin main
```

**Option C: Using GitHub CLI**
```bash
# Authenticate
gh auth login

# Create and push in one command
gh repo create skripsi-model-chipAI --public --source=. --remote=origin --push
```

---

### Step 4: Verify Push

1. **Check GitHub Repository**
   - Visit: `https://github.com/YOUR_USERNAME/skripsi-model-chipAI`
   - Verify all files are present

2. **Check Actions Tab**
   - Go to: `https://github.com/YOUR_USERNAME/skripsi-model-chipAI/actions`
   - CI/CD pipeline should start automatically

---

### Step 5: Configure Repository Settings

#### 5.1 Branch Protection (Important!)

1. Go to: **Settings → Branches → Add branch protection rule**
2. Branch name pattern: `main`
3. Check:
   - ✅ Require a pull request before merging
   - ✅ Require status checks to pass before merging
   - ✅ Require branches to be up to date before merging
   - ✅ Include administrators

#### 5.2 Enable GitHub Actions

1. Go to: **Settings → Actions → General**
2. Under "Actions permissions":
   - ✅ Allow all actions and reusable workflows

#### 5.3 Configure Secrets (for CI/CD)

Go to: **Settings → Secrets and variables → Actions → New repository secret**

Add these secrets:

| Name | Value | Description |
|------|-------|-------------|
| `ENCRYPTION_KEY` | `your-32-byte-secret-key` | AES-256 encryption key |
| `DATABASE_URL` | `postgres://...` | Production database URL |
| `DEPLOY_HOST` | `your.server.com` | Deployment server (optional) |
| `DEPLOY_SSH_KEY` | `-----BEGIN RSA PRIVATE KEY-----...` | SSH key for deployment (optional) |

---

### Step 6: Enable Security Features

#### 6.1 GitHub Security Tab

1. Go to: **Security → Security analysis**
2. Enable:
   - ✅ Dependabot alerts
   - ✅ Dependabot security updates
   - ✅ Code scanning (CodeQL)

#### 6.2 Configure Dependabot

Create `.github/dependabot.yml`:

```yaml
version: 2
updates:
  # Go dependencies
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
    open-pull-requests-limit: 10

  # GitHub Actions
  - package-ecosystem: "github-actions"
    directory: "/"
    schedule:
      interval: "weekly"

  # Docker
  - package-ecosystem: "docker"
    directory: "/"
    schedule:
      interval: "weekly"
```

---

## 🔧 Common Issues & Solutions

### Issue 1: "fatal: remote origin already exists"
```bash
# Remove existing remote
git remote remove origin

# Add again
git remote add origin https://github.com/YOUR_USERNAME/skripsi-model-chipAI.git
```

### Issue 2: "failed to push some refs"
```bash
# This happens if GitHub repo has commits
# Pull first, then push
git pull origin main --allow-unrelated-histories
git push -u origin main
```

### Issue 3: Large file rejected
```bash
# If you accidentally committed large files
git reset --hard HEAD~1
git add .
git commit -m "Fixed commit"
git push -f origin main
```

### Issue 4: Authentication fails repeatedly
```bash
# Clear credential cache (Windows)
control userpasswords2
# Or use:
git credential-manager-core erase

# Then re-authenticate
gh auth logout
gh auth login
```

---

## 📊 Post-Setup Checklist

- [ ] Repository created on GitHub
- [ ] Initial commit pushed
- [ ] CI/CD pipeline running (check Actions tab)
- [ ] Branch protection enabled
- [ ] Secrets configured
- [ ] Dependabot enabled
- [ ] Security features activated
- [ ] README displays correctly
- [ ] All badges working in README

---

## 🎯 Best Practices

### 1. Commit Messages
```bash
# Good commit messages
git commit -m "feat(auth): add JWT refresh token rotation"
git commit -m "fix(api): resolve nil pointer in calcium handler"
git commit -m "docs(readme): update installation instructions"
```

### 2. Branch Naming
```bash
# Feature branches
git checkout -b feature/add-new-endpoint

# Bug fixes
git checkout -b bugfix/fix-auth-issue

# Hotfixes
git checkout -b hotfix/critical-security-patch
```

### 3. Pull Requests
- Always create PR for main branch
- Link issues: `Closes #123`
- Request review from team members
- Wait for CI/CD to pass

### 4. Releases
```bash
# Create release tag
git tag -a v1.0.0 -m "Release version 1.0.0"
git push origin --tags

# Or use GitHub UI: Releases → Create new release
```

---

## 📞 Support

- **GitHub Docs:** https://docs.github.com/
- **Git Docs:** https://git-scm.com/doc
- **Issues:** Use GitHub Issues for project-specific questions

---

**Last Updated:** March 2026  
**Author:** I Nyoman Parta Yasa
