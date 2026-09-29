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
</script>

<div
	class="grid gap-4 lg:grid-cols-[220px_minmax(0,1fr)_220px]"
>
	<RoomSidebar
		{username}
		{userRole}
	/>

	<section
		class="flex h-[75vh] min-h-125 max-h-187.5 min-w-0 flex-col overflow-hidden rounded-2xl bg-white shadow-sm"
	>
		<ChatHeader {username} {userRole}/>

		<ChatMessages
			currentUsername={username}
		/>

		<MessageInput />
	</section>

	<OnlineUsers
		currentUsername={username}
	/>
</div>