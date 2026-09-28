export type AuthUser = {
	id: number;
	username: string;
	created_at: string;
};

export type AuthMode = 'login' | 'register';

export type AuthResponse = {
	data: AuthUser;
};

export type APIErrorResponse = {
	error?: string;
};
