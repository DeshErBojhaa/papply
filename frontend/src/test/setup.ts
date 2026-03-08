import '@testing-library/jest-dom/vitest';

// Required for React 19 + RTL: tells React to flush state updates inside act()
// Without this, act() warnings appear and state updates may not flush synchronously in tests.
(globalThis as unknown as Record<string, unknown>).IS_REACT_ACT_ENVIRONMENT = true;
