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

// Func to get current date as ISO to sent to server
export const getCurrentISODate = () => {
    return new Date().toISOString();
}
