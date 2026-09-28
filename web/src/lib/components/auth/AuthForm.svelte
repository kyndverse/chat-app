<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';

	import type { AuthMode } from '$lib/types/auth';

	let mode = $state<AuthMode>('login');

	let username = $state('');
	let password = $state('');
	let confirmPassword = $state('');

	const switchMode = () => {
		mode =
			mode === 'login'
				? 'register'
				: 'login';

		password = '';
		confirmPassword = '';

		authStore.clearError();
	};

	const submit = async () => {
		authStore.clearError();

		const cleanUsername = username
			.trim()
			.toLowerCase();

		if (!cleanUsername || !password) {
			authStore.error =
				'Username and password are required.';

			return;
		}

		if (
			mode === 'register' &&
			password !== confirmPassword
		) {
			authStore.error =
				'Passwords do not match.';

			return;
		}

		try {
			if (mode === 'login') {
				await authStore.login(
					cleanUsername,
					password
				);
			} else {
				await authStore.register(
					cleanUsername,
					password
				);
			}

			password = '';
			confirmPassword = '';
		} catch {
			// Error sudah disimpan oleh AuthStore.
		}
	};
</script>

<section
	class="mx-auto w-full max-w-md rounded-2xl bg-white p-6 shadow-sm"
>
	<div class="mb-6">
		<h2 class="text-xl font-semibold">
			{mode === 'login'
				? 'Welcome back'
				: 'Create account'}
		</h2>

		<p class="mt-1 text-sm text-gray-500">
			{mode === 'login'
				? 'Login to continue to your chats.'
				: 'Create an account to start chatting.'}
		</p>
	</div>

	<form
		class="space-y-4"
		onsubmit={(event) => {
			event.preventDefault();
			void submit();
		}}
	>
		<div class="space-y-1">
			<label
				for="username"
				class="text-sm font-medium"
			>
				Username
			</label>

			<input
				id="username"
				class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none transition focus:border-black"
				bind:value={username}
				placeholder="john"
				autocomplete="username"
				disabled={authStore.submitting}
			/>
		</div>

		<div class="space-y-1">
			<label
				for="password"
				class="text-sm font-medium"
			>
				Password
			</label>

			<input
				id="password"
				type="password"
				class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none transition focus:border-black"
				bind:value={password}
				placeholder="Minimum 8 characters"
				autocomplete={mode === 'login'
					? 'current-password'
					: 'new-password'}
				disabled={authStore.submitting}
			/>
		</div>

		{#if mode === 'register'}
			<div class="space-y-1">
				<label
					for="confirm-password"
					class="text-sm font-medium"
				>
					Confirm password
				</label>

				<input
					id="confirm-password"
					type="password"
					class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none transition focus:border-black"
					bind:value={confirmPassword}
					placeholder="Repeat password"
					autocomplete="new-password"
					disabled={authStore.submitting}
				/>
			</div>
		{/if}

		{#if authStore.error}
			<div
				class="rounded-xl border border-red-200 bg-red-50 px-4 py-3"
			>
				<p class="text-sm text-red-700">
					{authStore.error}
				</p>
			</div>
		{/if}

		<button
			type="submit"
			class="w-full rounded-xl bg-black px-4 py-2.5 font-medium text-white disabled:cursor-not-allowed disabled:opacity-50"
			disabled={authStore.submitting}
		>
			{#if authStore.submitting}
				Please wait...
			{:else if mode === 'login'}
				Login
			{:else}
				Register
			{/if}
		</button>
	</form>

	<div class="mt-5 text-center">
		<button
			type="button"
			class="text-sm text-gray-500 transition hover:text-black"
			onclick={switchMode}
			disabled={authStore.submitting}
		>
			{mode === 'login'
				? "Don't have an account? Register"
				: 'Already have an account? Login'}
		</button>
	</div>
</section>