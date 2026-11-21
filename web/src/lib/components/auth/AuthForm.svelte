<script lang="ts">
	import { authStore } from '$lib/stores/auth.svelte';
	import type { AuthMode } from '$lib/types/auth';
	import Icon from '$lib/components/common/Icon.svelte';

	let mode = $state<AuthMode>('login');

	let username = $state('');
	let password = $state('');
	let confirmPassword = $state('');

	let showPassword = $state(false);
	let showConfirmPassword = $state(false);

	const switchMode = (newMode: AuthMode) => {
		mode = newMode;
		password = '';
		confirmPassword = '';
		authStore.clearError();
	};

	const submit = async () => {
		authStore.clearError();

		const cleanUsername = username.trim().toLowerCase();

		if (!cleanUsername || !password) {
			authStore.error = 'Username and password are required.';
			return;
		}

		if (mode === 'register') {
			if (password.length < 8) {
				authStore.error = 'Password must be at least 8 characters long.';
				return;
			}
			if (password !== confirmPassword) {
				authStore.error = 'Passwords do not match.';
				return;
			}
		}

		try {
			if (mode === 'login') {
				await authStore.login(cleanUsername, password);
			} else {
				await authStore.register(cleanUsername, password);
			}

			password = '';
			confirmPassword = '';
		} catch {
			// Error is handled in authStore
		}
	};
</script>

<div class="mx-auto flex w-full max-w-md flex-col justify-center py-6">
	<div
		class="overflow-hidden rounded-3xl border border-slate-200/80 bg-white/95 p-8 shadow-xl shadow-slate-200/50 backdrop-blur-md"
	>
		<!-- Mode Switcher Tabs -->
		<div class="mb-8 flex rounded-2xl bg-slate-100 p-1.5">
			<button
				type="button"
				class={`flex-1 rounded-xl py-2.5 text-sm font-semibold transition-all ${
					mode === 'login'
						? 'bg-white text-slate-900 shadow-sm'
						: 'text-slate-600 hover:text-slate-900'
				}`}
				onclick={() => switchMode('login')}
			>
				Sign In
			</button>
			<button
				type="button"
				class={`flex-1 rounded-xl py-2.5 text-sm font-semibold transition-all ${
					mode === 'register'
						? 'bg-white text-slate-900 shadow-sm'
						: 'text-slate-600 hover:text-slate-900'
				}`}
				onclick={() => switchMode('register')}
			>
				Create Account
			</button>
		</div>

		<div class="mb-6">
			<h2 class="text-2xl font-bold tracking-tight text-slate-900">
				{mode === 'login' ? 'Welcome back' : 'Get started'}
			</h2>
			<p class="mt-1.5 text-sm text-slate-500">
				{mode === 'login'
					? 'Enter your credentials to access your channels.'
					: 'Create a new account to join the conversation.'}
			</p>
		</div>

		<form
			class="space-y-4"
			onsubmit={(event) => {
				event.preventDefault();
				void submit();
			}}
		>
			<div class="space-y-1.5">
				<label
					for="auth-username"
					class="text-xs font-semibold tracking-wider text-slate-600 uppercase"
				>
					Username
				</label>
				<div class="relative flex items-center">
					<div class="pointer-events-none absolute left-3.5 text-slate-400">
						<Icon name="user" size={17} />
					</div>
					<input
						id="auth-username"
						class="w-full rounded-xl border border-slate-300 bg-slate-50/50 py-2.5 pr-4 pl-10 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-2 focus:ring-indigo-500/20 focus:outline-none"
						bind:value={username}
						placeholder="e.g. john_doe"
						autocomplete="username"
						disabled={authStore.submitting}
					/>
				</div>
			</div>

			<div class="space-y-1.5">
				<label
					for="auth-password"
					class="text-xs font-semibold tracking-wider text-slate-600 uppercase"
				>
					Password
				</label>
				<div class="relative flex items-center">
					<div class="pointer-events-none absolute left-3.5 text-slate-400">
						<Icon name="lock" size={17} />
					</div>
					<input
						id="auth-password"
						type={showPassword ? 'text' : 'password'}
						class="w-full rounded-xl border border-slate-300 bg-slate-50/50 py-2.5 pr-11 pl-10 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-2 focus:ring-indigo-500/20 focus:outline-none"
						bind:value={password}
						placeholder={mode === 'login' ? 'Your password' : 'Min. 8 characters'}
						autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
						disabled={authStore.submitting}
					/>
					<button
						type="button"
						aria-label={showPassword ? 'Hide password' : 'Show password'}
						class="absolute right-3 text-slate-400 transition hover:text-slate-600"
						onclick={() => (showPassword = !showPassword)}
						tabindex={-1}
					>
						<Icon name={showPassword ? 'eye-off' : 'eye'} size={18} />
					</button>
				</div>
			</div>

			{#if mode === 'register'}
				<div class="space-y-1.5">
					<label
						for="auth-confirm-password"
						class="text-xs font-semibold tracking-wider text-slate-600 uppercase"
					>
						Confirm Password
					</label>
					<div class="relative flex items-center">
						<div class="pointer-events-none absolute left-3.5 text-slate-400">
							<Icon name="shield-check" size={17} />
						</div>
						<input
							id="auth-confirm-password"
							type={showConfirmPassword ? 'text' : 'password'}
							class="w-full rounded-xl border border-slate-300 bg-slate-50/50 py-2.5 pr-11 pl-10 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-2 focus:ring-indigo-500/20 focus:outline-none"
							bind:value={confirmPassword}
							placeholder="Re-enter password"
							autocomplete="new-password"
							disabled={authStore.submitting}
						/>
						<button
							type="button"
							aria-label={showConfirmPassword ? 'Hide confirm password' : 'Show confirm password'}
							class="absolute right-3 text-slate-400 transition hover:text-slate-600"
							onclick={() => (showConfirmPassword = !showConfirmPassword)}
							tabindex={-1}
						>
							<Icon name={showConfirmPassword ? 'eye-off' : 'eye'} size={18} />
						</button>
					</div>
				</div>
			{/if}

			{#if authStore.error}
				<div
					class="flex items-start gap-2.5 rounded-xl border border-red-200 bg-red-50 p-3.5 text-sm text-red-700"
				>
					<div class="mt-0.5 shrink-0 text-red-500">
						<Icon name="info" size={16} />
					</div>
					<p class="leading-snug">{authStore.error}</p>
				</div>
			{/if}

			<button
				type="submit"
				class="flex w-full items-center justify-center gap-2 rounded-xl bg-indigo-600 py-3 text-sm font-semibold text-white shadow-md shadow-indigo-600/20 transition hover:bg-indigo-500 active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-60"
				disabled={authStore.submitting}
			>
				{#if authStore.submitting}
					<span
						class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"
					></span>
					<span>Please wait...</span>
				{:else if mode === 'login'}
					<Icon name="log-in" size={17} />
					<span>Sign In</span>
				{:else}
					<Icon name="user-plus" size={17} />
					<span>Create Account</span>
				{/if}
			</button>
		</form>

		<div class="mt-6 border-t border-slate-100 pt-5 text-center">
			<button
				type="button"
				class="text-xs font-medium text-slate-500 transition hover:text-indigo-600"
				onclick={() => switchMode(mode === 'login' ? 'register' : 'login')}
				disabled={authStore.submitting}
			>
				{mode === 'login'
					? "Don't have an account? Sign up now"
					: 'Already registered? Sign in instead'}
			</button>
		</div>
	</div>
</div>
