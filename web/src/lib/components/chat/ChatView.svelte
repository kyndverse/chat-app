<script lang="ts">
	import ChatHeader from './ChatHeader.svelte';
	import ChatMessages from './ChatMessages.svelte';
	import MessageInput from './MessageInput.svelte';
	import OnlineUsers from './OnlineUsers.svelte';

	let {
		username
	}: {
		username: string;
	} = $props();
</script>

<div
	class="grid gap-4 lg:grid-cols-[1fr_240px]"
>
	<section
		class="flex h-[75vh] min-h-125 max-h-187.5 flex-col overflow-hidden rounded-2xl bg-white shadow-sm"
	>
		<ChatHeader {username} />

		<ChatMessages
			currentUsername={username}
		/>

		<MessageInput />
	</section>

	<OnlineUsers
		currentUsername={username}
	/>
</div>