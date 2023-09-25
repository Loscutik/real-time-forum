// Helper function to swap classes
export function swapClasses(element, remove, add) {
    element.classList.remove(remove);
    element.classList.add(add);
}

// Debounce function to limit the rate of execution
export const debounce = (func, delay) => {
    let debounceTimer;
    return function() {
        const context = this;
        const args = arguments;
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => func.apply(context, args), delay);
    };
};

export const getCurrentISODate = () => {
    return new Date().toISOString();
}
