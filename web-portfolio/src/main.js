// Copy-to-clipboard for the SSH command. Falls back to selecting the text
// when the Clipboard API is unavailable (e.g. non-HTTPS preview).
const button = document.getElementById('copy')
const command = document.getElementById('ssh-command')

let resetTimer

button.addEventListener('click', async () => {
    try {
        await navigator.clipboard.writeText(command.textContent.trim())
        button.textContent = 'copied'
    } catch {
        const range = document.createRange()
        range.selectNodeContents(command)
        const selection = window.getSelection()
        selection.removeAllRanges()
        selection.addRange(range)
        button.textContent = 'selected'
    }
    clearTimeout(resetTimer)
    resetTimer = setTimeout(() => {
        button.textContent = 'copy'
    }, 1600)
})
