<script setup>
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-white border-b border-gray-200">
      <div class="max-w-4xl mx-auto px-4 py-4 flex items-center justify-between">
        <RouterLink to="/" class="text-xl font-semibold text-gray-900">Belay</RouterLink>
      </div>
    </header>

    <main class="max-w-4xl mx-auto px-4 py-10">
      <RouterView />
    </main>
  </div>
</template>
