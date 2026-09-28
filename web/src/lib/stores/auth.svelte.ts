import { getMe, loginUser, logoutUser, registerUser } from '$lib/services/auth.service';

import type { AuthUser } from '$lib/types/auth';

class AuthStore {
	user = $state<AuthUser | null>(null);

	loading = $state(true);

	submitting = $state(false);

	error = $state('');

	loggingOut = $state(false);

	async initialize() {
		this.loading = true;
		this.error = '';

		try {
			this.user = await getMe();
		} catch (error) {
			console.error('failed to restore session:', error);

			this.user = null;
		} finally {
			this.loading = false;
		}
	}

	async login(username: string, password: string) {
		this.submitting = true;
		this.error = '';

		try {
			this.user = await loginUser(username, password);
		} catch (error) {
			this.error = error instanceof Error ? error.message : 'Failed to login';

			throw error;
		} finally {
			this.submitting = false;
		}
	}

	async register(username: string, password: string) {
		this.submitting = true;
		this.error = '';

		try {
			/*
			 * Register belum membuat session.
			 * Maka setelah register berhasil
			 * kita langsung login.
			 */
			await registerUser(username, password);

			this.user = await loginUser(username, password);
		} catch (error) {
			this.error = error instanceof Error ? error.message : 'Failed to register';

			throw error;
		} finally {
			this.submitting = false;
		}
	}

	async logout() {
		this.loggingOut = true;
		this.error = '';

		try {
			await logoutUser();

			this.user = null;
		} catch (error) {
			this.error = error instanceof Error ? error.message : 'Failed to logout';

			throw error;
		} finally {
			this.loggingOut = false;
		}
	}

	clearError() {
		this.error = '';
	}

	clear() {
		this.user = null;
		this.error = '';
	}
}

export const authStore = new AuthStore();
