<script lang="ts">
	import type { ChatMessage } from '$lib/types/chat';
	import Avatar from '$lib/components/common/Avatar.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	let {
		message,
		currentUsername,
		showAvatar = true,
		showSender = true
	}: {
		message: ChatMessage;
		currentUsername: string;
		showAvatar?: boolean;
		showSender?: boolean;
	} = $props();

	let ownMessage = $derived(message.username === currentUsername);
	let copied = $state(false);

	const copyText = async () => {
		if (!message.content) return;
		try {
			await navigator.clipboard.writeText(message.content);
			copied = true;
			setTimeout(() => {
				copied = false;
			}, 2000);
		} catch (err) {
			console.error('Failed to copy message:', err);
		}
	};

	const formatTime = (dateStr?: string) => {
		if (!dateStr) return '';
		const d = new Date(dateStr);
		if (isNaN(d.getTime())) return '';
		return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	};
</script>

<div
	class={`group relative flex items-end gap-2.5 ${ownMessage ? 'justify-end' : 'justify-start'}`}
>
	<!-- Avatar for other users -->
	{#if !ownMessage}
		<div class="w-8 shrink-0">
			{#if showAvatar}
				<Avatar username={message.username} size="sm" />
			{/if}
		</div>
	{/if}

	<!-- Bubble Container with Hover Toolbar -->
	<div class={`relative max-w-[78%] sm:max-w-[70%]`}>
		<!-- Quick Actions Bar on Hover -->
		<div
			class={`absolute -top-3 z-10 hidden items-center gap-1 rounded-lg border border-slate-200 bg-white px-1.5 py-0.5 shadow-md group-hover:flex ${
				ownMessage ? 'right-2' : 'left-2'
			}`}
		>
			<button
				type="button"
				class="flex items-center gap-1 text-[11px] font-medium text-slate-500 transition hover:text-slate-800"
				onclick={copyText}
				title="Copy message"
			>
				{#if copied}
					<Icon name="check" size={13} class="text-emerald-600" />
					<span class="text-emerald-600">Copied</span>
				{:else}
					<Icon name="copy" size={13} />
					<span>Copy</span>
				{/if}
			</button>
		</div>

		<!-- Bubble Body -->
		<div
			class={`rounded-2xl px-4 py-2.5 text-sm shadow-xs transition-shadow ${
				ownMessage
					? 'rounded-br-xs bg-indigo-600 text-white shadow-indigo-600/10'
					: 'rounded-bl-xs border border-slate-200/80 bg-white text-slate-900 shadow-slate-100'
			}`}
		>
			{#if !ownMessage && showSender}
				<div class="mb-1 flex items-center gap-2">
					<span class="text-xs font-bold text-indigo-600">
						{message.username}
					</span>
				</div>
			{/if}

			<p class="leading-relaxed break-words whitespace-pre-wrap">
				{message.content}
			</p>

			{#if message.created_at}
				<div
					class={`mt-1 flex items-center justify-end gap-1 text-[10px] ${ownMessage ? 'text-indigo-200' : 'text-slate-400'}`}
				>
					<span>{formatTime(message.created_at)}</span>
					{#if ownMessage}
						<Icon name="check" size={12} class="opacity-80" />
					{/if}
				</div>
			{/if}
		</div>
	</div>
</div>
