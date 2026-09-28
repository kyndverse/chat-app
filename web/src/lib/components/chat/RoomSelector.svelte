<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';

	let {
		username
	}: {
		username: string;
	} = $props();

	const joinRoom = () => {
		chatStore.connect(
			chatStore.room,
			username
		);
	};
</script>

<section
	class="mx-auto w-full max-w-lg rounded-2xl bg-white p-6 shadow-sm"
>
	<div class="mb-6">
		<p class="text-sm text-gray-500">
			Signed in as
		</p>

		<h2 class="text-xl font-semibold">
			{username}
		</h2>
	</div>

	<div class="space-y-4">
		<div class="space-y-1">
			<label
				for="room"
				class="text-sm font-medium"
			>
				Room
			</label>

			<input
				id="room"
				class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none transition focus:border-black"
				bind:value={chatStore.room}
				placeholder="general"
				disabled={chatStore.connecting}
				onkeydown={(event) => {
					if (
						event.key ===
						'Enter'
					) {
						joinRoom();
					}
				}}
			/>
		</div>

		{#if chatStore.connectionError}
			<div
				class="rounded-xl border border-red-200 bg-red-50 px-4 py-3"
			>
				<p class="text-sm text-red-700">
					{chatStore.connectionError}
				</p>
			</div>
		{/if}

		<button
			class="w-full rounded-xl bg-black px-4 py-2.5 font-medium text-white disabled:cursor-not-allowed disabled:opacity-50"
			onclick={joinRoom}
			disabled={
				chatStore.connecting ||
				!chatStore.room.trim()
			}
		>
			{chatStore.connecting
				? 'Connecting...'
				: 'Join Room'}
		</button>
	</div>
</section>