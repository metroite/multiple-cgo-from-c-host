#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <stdint.h>
#include "libgo-host.h"

void load_vendor()
{
    // 1. Load only the plugin library dynamically
    void *handle = dlopen("./plugins/Test/symbols", RTLD_NOW);
    if (!handle)
    {
        fprintf(stderr, "Failed to load plugin: %s\n", dlerror());
        return;
    }

    // 2. Extract the symbol provider from the plugin
    void *(*get_symbols)(void) = dlsym(handle, "GetSymbols");
    if (!get_symbols)
    {
        fprintf(stderr, "Symbol lookup failed: %s\n", dlerror());
        dlclose(handle);
        return;
    }

    // 3. Execute to get the map pointer
    void *symbolsPtr = get_symbols();

    // 4. Call the host function directly
    // The linker ensures 'GoHost_RegisterVendor' points to the correct address
    printf("Ptr: %p\n", symbolsPtr);
    GoHost_RegisterVendor(symbolsPtr);
}

int main()
{
    load_vendor();
    return 0;
}
