// Copy-to-clipboard for the SSH command. Falls back to selecting the text
// when the Clipboard API is unavailable (e.g. non-HTTPS preview).
const button = document.getElementById('copy')
const command = document.getElementById('ssh-command')
const status = document.getElementById('copy-status')

let resetTimer

button.addEventListener('click', async () => {
    try {
        await navigator.clipboard.writeText(command.textContent.trim())
        button.textContent = 'copied'
        status.textContent = 'SSH command copied'
    } catch {
        const range = document.createRange()
        range.selectNodeContents(command)
        const selection = window.getSelection()
        selection.removeAllRanges()
        selection.addRange(range)
        button.textContent = 'selected'
        status.textContent = 'SSH command selected, press Ctrl+C or Cmd+C to copy'
    }
    clearTimeout(resetTimer)
    resetTimer = setTimeout(() => {
        button.textContent = 'copy'
        status.textContent = ''
    }, 1600)
})
