export interface User {
    id: string;
    email: string;
    first_name: string;
    last_name: string;
    is_verified: boolean;
    mfa_enabled: boolean;
    onboarding_completed: boolean;
    role: 'user' | 'admin';
    created_at: string;
    updated_at: string;
  }