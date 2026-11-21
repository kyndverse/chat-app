<script lang="ts">
	type AvatarSize = 'xs' | 'sm' | 'md' | 'lg' | 'xl';

	let {
		username = '?',
		size = 'md',
		showStatus = false,
		online = false,
		class: className = ''
	}: {
		username?: string;
		size?: AvatarSize;
		showStatus?: boolean;
		online?: boolean;
		class?: string;
	} = $props();

	const palettes = [
		'from-indigo-500 to-indigo-700 text-white',
		'from-emerald-500 to-teal-700 text-white',
		'from-rose-500 to-pink-700 text-white',
		'from-amber-500 to-orange-700 text-white',
		'from-violet-500 to-purple-700 text-white',
		'from-cyan-500 to-blue-700 text-white',
		'from-fuchsia-500 to-pink-700 text-white',
		'from-teal-500 to-emerald-700 text-white'
	];

	const getHash = (str: string) => {
		let hash = 0;
		for (let i = 0; i < str.length; i++) {
			hash = (hash << 5) - hash + str.charCodeAt(i);
			hash |= 0;
		}
		return Math.abs(hash);
	};

	let colorGradient = $derived(palettes[getHash(username || '?') % palettes.length]);

	let initials = $derived.by(() => {
		const name = (username || '?').trim();
		if (!name) return '?';
		const parts = name.split(/[\s._-]+/).filter(Boolean);
		if (parts.length >= 2) {
			return (parts[0][0] + parts[1][0]).toUpperCase();
		}
		return name.slice(0, 2).toUpperCase();
	});

	const sizeClasses: Record<AvatarSize, { box: string; font: string; dot: string }> = {
		xs: { box: 'w-6 h-6', font: 'text-[10px]', dot: 'w-2 h-2 ring-1' },
		sm: { box: 'w-8 h-8', font: 'text-xs', dot: 'w-2.5 h-2.5 ring-1.5' },
		md: { box: 'w-10 h-10', font: 'text-sm', dot: 'w-3 h-3 ring-2' },
		lg: { box: 'w-12 h-12', font: 'text-base', dot: 'w-3.5 h-3.5 ring-2' },
		xl: { box: 'w-16 h-16', font: 'text-xl', dot: 'w-4 h-4 ring-2' }
	};
</script>

<div class={`relative inline-flex shrink-0 select-none ${className}`}>
	<div
		class={`flex items-center justify-center rounded-full bg-gradient-to-br font-semibold shadow-xs ${sizeClasses[size].box} ${sizeClasses[size].font} ${colorGradient}`}
		title={username}
	>
		<span>{initials}</span>
	</div>

	{#if showStatus}
		<span
			class={`absolute right-0 bottom-0 rounded-full ring-white ${sizeClasses[size].dot} ${
				online ? 'bg-emerald-500' : 'bg-slate-400'
			}`}
		></span>
	{/if}
</div>
