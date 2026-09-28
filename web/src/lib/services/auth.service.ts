import { API_URL } from '$lib/config/api';

import type { APIErrorResponse, AuthResponse, AuthUser } from '$lib/types/auth';

async function getErrorMessage(response: Response, fallback: string): Promise<string> {
	try {
		const data: APIErrorResponse = await response.json();

		return data.error ?? fallback;
	} catch {
		return fallback;
	}
}

export async function getMe(): Promise<AuthUser | null> {
	const response = await fetch(`${API_URL}/api/auth/me`, {
		credentials: 'include'
	});

	if (response.status === 401) {
		return null;
	}

	if (!response.ok) {
		throw new Error(await getErrorMessage(response, 'Failed to restore session'));
	}

	const result: AuthResponse = await response.json();

	return result.data;
}

export async function loginUser(username: string, password: string): Promise<AuthUser> {
	const response = await fetch(`${API_URL}/api/auth/login`, {
		method: 'POST',

		credentials: 'include',

		headers: {
			'Content-Type': 'application/json'
		},

		body: JSON.stringify({
			username,
			password
		})
	});

	if (!response.ok) {
		throw new Error(await getErrorMessage(response, 'Failed to login'));
	}

	const result: AuthResponse = await response.json();

	return result.data;
}

export async function registerUser(username: string, password: string): Promise<AuthUser> {
	const response = await fetch(`${API_URL}/api/auth/register`, {
		method: 'POST',

		credentials: 'include',

		headers: {
			'Content-Type': 'application/json'
		},

		body: JSON.stringify({
			username,
			password
		})
	});

	if (!response.ok) {
		throw new Error(await getErrorMessage(response, 'Failed to register'));
	}

	const result: AuthResponse = await response.json();

	return result.data;
}

export async function logoutUser(): Promise<void> {
	const response = await fetch(`${API_URL}/api/auth/logout`, {
		method: 'POST',
		credentials: 'include'
	});

	if (!response.ok) {
		throw new Error(await getErrorMessage(response, 'Failed to logout'));
	}
}