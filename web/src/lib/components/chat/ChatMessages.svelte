<script lang="ts">
	import { tick } from 'svelte';
	import MessageBubble from './MessageBubble.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';
	import Icon from '$lib/components/common/Icon.svelte';
	import type { ChatMessage } from '$lib/types/chat';

	let {
		currentUsername
	}: {
		currentUsername: string;
	} = $props();

	let container: HTMLDivElement | null = null;
	let showScrollButton = $state(false);

	const isNearBottom = () => {
		if (!container) return true;
		const threshold = 120;
		return container.scrollHeight - container.scrollTop - container.clientHeight < threshold;
	};

	const scrollToBottom = async (smooth = false) => {
		await tick();
		if (!container) return;
		if (smooth) {
			container.scrollTo({ top: container.scrollHeight, behavior: 'smooth' });
		} else {
			container.scrollTop = container.scrollHeight;
		}
		showScrollButton = false;
	};

	const handleScroll = () => {
		if (!container) return;
		showScrollButton = !isNearBottom();
	};

	$effect(() => {
		// Reactive dependency on message count
		const count = chatStore.messages.length;
		if (count > 0) {
			// If near bottom or sending own message, scroll down
			void scrollToBottom();
		}
	});

	// Date divider helper
	const formatDateDivider = (dateStr?: string) => {
		if (!dateStr) return '';
		const d = new Date(dateStr);
		if (isNaN(d.getTime())) return '';
		const today = new Date();
		const yesterday = new Date();
		yesterday.setDate(today.getDate() - 1);

		if (d.toDateString() === today.toDateString()) {
			return 'Today';
		} else if (d.toDateString() === yesterday.toDateString()) {
			return 'Yesterday';
		}
		return d.toLocaleDateString(undefined, {
			month: 'short',
			day: 'numeric',
			year: d.getFullYear() !== today.getFullYear() ? 'numeric' : undefined
		});
	};

	// Helper to check if two messages are on different dates
	const isDifferentDate = (msg1?: ChatMessage, msg2?: ChatMessage) => {
		if (!msg1?.created_at || !msg2?.created_at) return false;
		const d1 = new Date(msg1.created_at).toDateString();
		const d2 = new Date(msg2.created_at).toDateString();
		return d1 !== d2;
	};

	// Helper to check if message should cluster with previous
	const isClustered = (prevMsg?: ChatMessage, currentMsg?: ChatMessage) => {
		if (!prevMsg || !currentMsg) return false;
		if (prevMsg.type !== 'message' || currentMsg.type !== 'message') return false;
		if (prevMsg.username !== currentMsg.username) return false;
		if (isDifferentDate(prevMsg, currentMsg)) return false;

		// Within 4 minutes
		if (prevMsg.created_at && currentMsg.created_at) {
			const diff =
				new Date(currentMsg.created_at).getTime() - new Date(prevMsg.created_at).getTime();
			return diff < 4 * 60 * 1000;
		}
		return true;
	};
</script>

<div class="relative min-h-0 flex-1 bg-slate-50/60">
	<div bind:this={container} onscroll={handleScroll} class="h-full overflow-y-auto p-4 sm:p-6">
		<!-- Empty State / Welcome Banner -->
		{#if chatStore.messages.length === 0}
			<div class="flex h-full flex-col items-center justify-center text-center">
				<div
					class="flex h-16 w-16 items-center justify-center rounded-2xl bg-indigo-50 text-indigo-600 shadow-xs"
				>
					<Icon name="message-square" size={32} />
				</div>
				<h3 class="mt-4 text-base font-bold text-slate-800">
					Welcome to #{chatStore.roomName || 'channel'}!
				</h3>
				<p class="mt-1 max-w-xs text-xs text-slate-500">
					This is the start of your message history. Send a message to start the conversation!
				</p>
			</div>
		{/if}

		<div class="space-y-3">
			{#each chatStore.messages as message, index (message.id ?? `${message.type}-${index}`)}
				{@const prev = index > 0 ? chatStore.messages[index - 1] : undefined}
				{@const next =
					index < chatStore.messages.length - 1 ? chatStore.messages[index + 1] : undefined}
				{@const diffDate = index === 0 || isDifferentDate(prev, message)}
				{@const clusteredWithPrev = isClustered(prev, message)}
				{@const clusteredWithNext = isClustered(message, next)}

				<!-- Date Divider -->
				{#if diffDate && message.created_at}
					<div class="my-4 flex items-center justify-center">
						<span
							class="rounded-full border border-slate-200/80 bg-white/90 px-3 py-1 text-[11px] font-semibold text-slate-500 shadow-xs backdrop-blur-xs"
						>
							{formatDateDivider(message.created_at)}
						</span>
					</div>
				{/if}

				{#if message.type === 'message'}
					<div class={clusteredWithPrev ? 'mt-1' : 'mt-3.5'}>
						<MessageBubble
							{message}
							{currentUsername}
							showSender={!clusteredWithPrev}
							showAvatar={!clusteredWithNext}
						/>
					</div>
				{:else if message.type === 'user_joined'}
					<div class="my-2 flex justify-center">
						<div
							class="inline-flex items-center gap-1.5 rounded-full border border-emerald-100 bg-emerald-50/80 px-3 py-1 text-xs text-emerald-700"
						>
							<span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
							<span class="font-semibold">{message.username}</span> joined the room
						</div>
					</div>
				{:else if message.type === 'user_left'}
					<div class="my-2 flex justify-center">
						<div
							class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-100/80 px-3 py-1 text-xs text-slate-600"
						>
							<span class="h-1.5 w-1.5 rounded-full bg-slate-400"></span>
							<span class="font-semibold">{message.username}</span> left the room
						</div>
					</div>
				{/if}
			{/each}
		</div>
	</div>

	<!-- Floating Jump to Latest Button -->
	{#if showScrollButton}
		<div class="absolute bottom-4 left-1/2 -translate-x-1/2">
			<button
				type="button"
				class="flex items-center gap-1.5 rounded-full border border-slate-200 bg-white px-3.5 py-1.5 text-xs font-semibold text-slate-700 shadow-lg transition hover:bg-slate-50 hover:text-slate-900 active:scale-95"
				onclick={() => void scrollToBottom(true)}
			>
				<Icon name="arrow-down" size={14} />
				<span>Jump to latest</span>
			</button>
		</div>
	{/if}
</div>
