// Create a new audio context.
const audioContext = new (window.AudioContext || window.webkitAudioContext)();

// Store the loaded sound buffers.
const soundBuffers = {};

// Function to load a sound from a URL.
async function loadSound(name, url) {
    try {
        const response = await fetch(url);
        const arrayBuffer = await response.arrayBuffer();
        const audioBuffer = await audioContext.decodeAudioData(arrayBuffer);
        soundBuffers[name] = audioBuffer;
        console.log(`Sound '${name}' loaded successfully.`);
    } catch (error) {
        console.error(`Failed to load sound '${name}':`, error);
    }
}

// Function to play a loaded sound by name.
function playSound(name) {
    if (audioContext.state === 'suspended') {
        audioContext.resume();
    }
    
    const source = audioContext.createBufferSource();
    source.buffer = soundBuffers[name];
    if (!source.buffer) {
        console.warn(`Sound '${name}' not found or not loaded yet.`);
        return;
    }
    source.connect(audioContext.destination);
    source.start(0);
}

// Pre-load all the sounds we need.
loadSound('laser', 'assets/laser.mp3');
loadSound('explosion', 'assets/explosion.mp3');

// Expose the playSound function to the global scope so Go can call it.
window.playSound = playSound;
