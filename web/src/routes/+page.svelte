<script lang="ts">
	import logo from '$lib/assets/mi_logo.png';
	import { onMount } from 'svelte';
	import AuthForm from '$lib/components/auth/AuthForm.svelte';
	import ChatView from '$lib/components/chat/ChatView.svelte';
	import Avatar from '$lib/components/common/Avatar.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	import { authStore } from '$lib/stores/auth.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';
	import { roomStore } from '$lib/stores/room.svelte';

	let initializedUserID: number | null = null;

	const logout = async () => {
		chatStore.clear();
		roomStore.clear();

		try {
			await authStore.logout();
			initializedUserID = null;
		} catch (error) {
			console.error('logout failed:', error);
		}
	};

	onMount(() => {
		void authStore.initialize();

		return () => {
			chatStore.destroy();
			roomStore.clear();
		};
	});

	const initializeRooms = async (username: string) => {
		await roomStore.load();
		const room = roomStore.selectedRoom;
		if (!room) return;

		chatStore.connect(room, username);
	};

	$effect(() => {
		const user = authStore.user;

		if (!user) {
			if (initializedUserID !== null) {
				chatStore.clear();
				roomStore.clear();
				initializedUserID = null;
			}
			return;
		}

		if (initializedUserID === user.id) {
			return;
		}

		initializedUserID = user.id;
		void initializeRooms(user.username);
	});
</script>

<svelte:head>
	<title>Realtime Chat App</title>
	<meta name="description" content="Realtime desktop chat built with SvelteKit, Tauri and Go" />
</svelte:head>

<main
	class="flex h-screen w-screen flex-col overflow-hidden bg-slate-100 p-3 font-sans text-slate-900 antialiased sm:p-4"
>
	<!-- App Top Navigation Bar -->
	<header
		class="flex shrink-0 items-center justify-between rounded-2xl border border-slate-200/80 bg-white/95 px-5 py-3 shadow-xs backdrop-blur-xs"
	>
		<!-- Brand & Logo -->
		<div class="flex items-center gap-3">
			<img src={logo} alt="Chat App Logo" class="h-8 w-8 rounded-xl object-contain shadow-xs" />
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-sm font-bold tracking-tight text-slate-900">Manusia Intelek</h1>
					<span class="rounded-md bg-indigo-50 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700">
						Chat
					</span>
				</div>
				<p class="text-[10px] text-slate-400">Desktop & Web</p>
			</div>
		</div>

		<!-- User Controls -->
		{#if authStore.user}
			<div class="flex items-center gap-3">
				<!-- User Profile Pill -->
				<div
					class="flex items-center gap-2.5 rounded-xl border border-slate-100 bg-slate-50/80 py-1 pr-3 pl-2"
				>
					<Avatar username={authStore.user.username} size="xs" />
					<div class="text-left">
						<p class="text-xs leading-tight font-bold text-slate-800">
							{authStore.user.username}
						</p>
						<p class="text-[9px] font-medium tracking-wider text-indigo-600 uppercase">
							{authStore.user.role}
						</p>
					</div>
				</div>

				<!-- Logout Button -->
				<button
					type="button"
					class="flex items-center gap-1.5 rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-600 transition hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600 active:scale-95 disabled:opacity-50"
					onclick={() => void logout()}
					disabled={authStore.loggingOut}
					title="Sign out"
				>
					<Icon name="logout" size={14} />
					<span class="hidden sm:inline"
						>{authStore.loggingOut ? 'Signing out...' : 'Sign out'}</span
					>
				</button>
			</div>
		{/if}
	</header>

	<!-- Main Workspace Area -->
	<div class="min-h-0 flex-1 pt-3">
		{#if authStore.loading}
			<section
				class="flex h-full items-center justify-center rounded-2xl border border-slate-200/80 bg-white shadow-xs"
			>
				<div class="flex flex-col items-center gap-3">
					<span
						class="h-8 w-8 animate-spin rounded-full border-3 border-indigo-600 border-t-transparent"
					></span>
					<p class="text-xs font-medium text-slate-500">Authenticating session...</p>
				</div>
			</section>
		{:else if !authStore.user}
			<div class="flex h-full items-center justify-center overflow-y-auto">
				<AuthForm />
			</div>
		{:else if roomStore.loading}
			<section
				class="flex h-full items-center justify-center rounded-2xl border border-slate-200/80 bg-white shadow-xs"
			>
				<div class="flex flex-col items-center gap-3">
					<span
						class="h-8 w-8 animate-spin rounded-full border-3 border-indigo-600 border-t-transparent"
					></span>
					<p class="text-xs font-medium text-slate-500">Loading channels...</p>
				</div>
			</section>
		{:else if roomStore.error}
			<section
				class="flex h-full items-center justify-center rounded-2xl border border-slate-200/80 bg-white p-6 shadow-xs"
			>
				<div class="max-w-sm text-center">
					<div
						class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600"
					>
						<Icon name="info" size={24} />
					</div>
					<h3 class="mt-3 text-sm font-bold text-slate-900">Failed to load channels</h3>
					<p class="mt-1 text-xs text-slate-500">{roomStore.error}</p>
					<button
						type="button"
						class="mt-4 inline-flex items-center gap-1.5 rounded-xl bg-slate-900 px-4 py-2 text-xs font-semibold text-white transition hover:bg-slate-800"
						onclick={() => authStore.user && void initializeRooms(authStore.user.username)}
					>
						<Icon name="refresh" size={13} />
						<span>Retry</span>
					</button>
				</div>
			</section>
		{:else if !roomStore.selectedRoom}
			<section
				class="flex h-full items-center justify-center rounded-2xl border border-slate-200/80 bg-white p-6 shadow-xs"
			>
				<div class="text-center">
					<p class="text-sm font-medium text-slate-500">No rooms available.</p>
					<button
						type="button"
						class="mt-3 inline-flex items-center gap-1.5 rounded-xl border border-slate-200 px-3 py-1.5 text-xs font-semibold text-slate-700 hover:bg-slate-50"
						onclick={() => authStore.user && void initializeRooms(authStore.user.username)}
					>
						<Icon name="refresh" size={13} />
						<span>Refresh</span>
					</button>
				</div>
			</section>
		{:else}
			<ChatView username={authStore.user.username} userRole={authStore.user.role} />
		{/if}
	</div>
</main>
