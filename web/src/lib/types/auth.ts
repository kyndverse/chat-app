export type AuthUser = {
	id: number;
	username: string;
	role: UserRole;
	created_at: string;
};

export type AuthMode = 'login' | 'register';
export type UserRole = 'user' | 'admin';

export type AuthResponse = {
	data: AuthUser;
};

export type APIErrorResponse = {
	error?: string;
};
