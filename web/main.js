async function runWasm() {
    const go = new Go();
    const wasmModule = await WebAssembly.instantiateStreaming(
        fetch("main.wasm"),
        go.importObject
    );
    go.run(wasmModule.instance);
}

runWasm();