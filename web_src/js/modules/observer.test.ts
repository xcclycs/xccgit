import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {registerGlobalInitFunc, registerGlobalSelectorFunc, initGlobalSelectorObserver, registerGlobalEventFunc} from './observer.ts';

// Mock dependencies
vi.mock('./fomantic/base.ts', () => ({
  initAriaLabels: vi.fn(),
}));

vi.mock('../utils/dom.ts', () => ({
  isDocumentFragmentOrElementNode: vi.fn().mockReturnValue(true),
}));

describe('observer', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    document.body.innerHTML = '';
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  describe('registerGlobalInitFunc', () => {
    it('should register init function', () => {
      const handler = vi.fn();
      registerGlobalInitFunc('testInit', handler);

      // Create element with matching attribute
      const el = document.createElement('div');
      el.setAttribute('data-global-init', 'testInit');
      document.body.appendChild(el);

      // Initialize observer
      initGlobalSelectorObserver(null);

      expect(handler).toHaveBeenCalledWith(el);
    });

    it('should throw error when called after initGlobalSelectorObserver', () => {
      initGlobalSelectorObserver(null);

      expect(() => {
        registerGlobalInitFunc('lateInit', vi.fn());
      }).toThrow('registerGlobalInitFunc() must be called before initGlobalSelectorObserver()');
    });

    it('should not re-initialize already initialized elements', () => {
      const handler = vi.fn();
      registerGlobalInitFunc('testInit', handler);

      const el = document.createElement('div');
      el.setAttribute('data-global-init', 'testInit');
      document.body.appendChild(el);

      initGlobalSelectorObserver(null);

      // Trigger another initialization (e.g., from DOM mutation)
      handler.mockClear();
      el.dispatchEvent(new Event('test'));

      // Element should not be re-initialized
      expect(handler).not.toHaveBeenCalled();
    });
  });

  describe('registerGlobalSelectorFunc', () => {
    it('should register selector handler', () => {
      const handler = vi.fn();
      registerGlobalSelectorFunc('.test-class', handler);

      const el = document.createElement('div');
      el.className = 'test-class';
      document.body.appendChild(el);

      initGlobalSelectorObserver(null);

      expect(handler).toHaveBeenCalledWith(el);
    });

    it('should call handler for elements added after init', () => {
      const handler = vi.fn();
      registerGlobalSelectorFunc('.dynamic-class', handler);

      initGlobalSelectorObserver(null);

      // Add element after initialization
      const el = document.createElement('div');
      el.className = 'dynamic-class';
      document.body.appendChild(el);

      // Wait for MutationObserver to process
      return new Promise(resolve => setTimeout(resolve, 10)).then(() => {
        expect(handler).toHaveBeenCalledWith(el);
      });
    });
  });

  describe('registerGlobalEventFunc', () => {
    it('should register event handler', () => {
      const handler = vi.fn();
      registerGlobalEventFunc('click', 'testClick', handler);

      const el = document.createElement('div');
      el.setAttribute('data-global-click', 'testClick');
      document.body.appendChild(el);

      initGlobalSelectorObserver(null);

      el.click();

      expect(handler).toHaveBeenCalledWith(el, expect.any(Event));
    });

    it('should throw error for undefined event function', () => {
      initGlobalSelectorObserver(null);

      const el = document.createElement('div');
      el.setAttribute('data-global-click', 'undefinedFunc');
      document.body.appendChild(el);

      expect(() => {
        el.click();
      }).toThrow('Global event function "click:undefinedFunc" not found');
    });
  });

  describe('initGlobalSelectorObserver', () => {
    it('should throw error when called twice', () => {
      initGlobalSelectorObserver(null);

      expect(() => {
        initGlobalSelectorObserver(null);
      }).toThrow('initGlobalSelectorObserver() already called');
    });

    it('should use performance tracer when provided', () => {
      const perfTracer = {
        recordCall: vi.fn(),
      };

      const handler = vi.fn();
      registerGlobalSelectorFunc('.traced', handler);

      const el = document.createElement('div');
      el.className = 'traced';
      document.body.appendChild(el);

      initGlobalSelectorObserver(perfTracer);

      expect(perfTracer.recordCall).toHaveBeenCalled();
    });

    it('should handle MutationObserver mutations', async () => {
      const handler = vi.fn();
      registerGlobalSelectorFunc('.mutation-test', handler);

      initGlobalSelectorObserver(null);

      const el = document.createElement('div');
      el.className = 'mutation-test';
      document.body.appendChild(el);

      // Wait for MutationObserver to process
      await new Promise(resolve => setTimeout(resolve, 50));

      expect(handler).toHaveBeenCalledWith(el);
    });
  });

  describe('error handling', () => {
    it('should throw error for undefined init function', () => {
      const el = document.createElement('div');
      el.setAttribute('data-global-init', 'undefinedInit');
      document.body.appendChild(el);

      expect(() => {
        initGlobalSelectorObserver(null);
      }).toThrow('Global init function "undefinedInit" not found');
    });
  });
});