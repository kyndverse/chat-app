<script lang="ts">
	import ChatHeader from './ChatHeader.svelte';
	import ChatMessages from './ChatMessages.svelte';
	import MessageInput from './MessageInput.svelte';
	import OnlineUsers from './OnlineUsers.svelte';
	import RoomSidebar from './RoomSidebar.svelte';

	import type { UserRole } from '$lib/types/auth';

	let {
		username,
		userRole
	}: {
		username: string;
		userRole: UserRole;
	} = $props();

	let showOnlineUsers = $state(true);

	const toggleOnlineUsers = () => {
		showOnlineUsers = !showOnlineUsers;
	};
</script>

<div
	class="flex h-full min-h-0 flex-1 overflow-hidden rounded-2xl border border-slate-200/80 bg-white shadow-xs"
>
	<!-- Left: Channels / Rooms Sidebar -->
	<div class="w-64 shrink-0 sm:w-72">
		<RoomSidebar {username} {userRole} />
	</div>

	<!-- Center: Main Chat Area -->
	<section class="flex min-w-0 flex-1 flex-col overflow-hidden bg-slate-50/50">
		<ChatHeader {username} {userRole} {showOnlineUsers} ontoggleOnlineUsers={toggleOnlineUsers} />

		<ChatMessages currentUsername={username} />

		<MessageInput />
	</section>

	<!-- Right: Online Users Drawer -->
	{#if showOnlineUsers}
		<div class="hidden w-60 shrink-0 md:block">
			<OnlineUsers currentUsername={username} />
		</div>
	{/if}
</div>
