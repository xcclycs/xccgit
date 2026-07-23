import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';
import {initGlobalShortcut} from './shortcut.ts';

// Mock the observer module
vi.mock('./observer.ts', () => ({
  registerGlobalInitFunc: vi.fn(),
}));

describe('shortcut', () => {
  let kbd: HTMLElement;
  let input: HTMLInputElement;
  let wrapper: HTMLElement;

  beforeEach(() => {
    vi.clearAllMocks();

    // Create test elements
    wrapper = document.createElement('div');
    wrapper.className = 'global-shortcut-wrapper';

    kbd = document.createElement('kbd');
    kbd.setAttribute('data-shortcut-keys', 's');

    input = document.createElement('input');

    wrapper.appendChild(kbd);
    wrapper.appendChild(input);
    document.body.appendChild(wrapper);

    // Initialize shortcut handler
    initGlobalShortcut();
  });

  afterEach(() => {
    document.body.removeChild(wrapper);
    vi.clearAllMocks();
  });

  describe('keyboard shortcut handling', () => {
    it('should not trigger shortcuts when typing in input fields', () => {
      const inputEl = document.createElement('input');
      document.body.appendChild(inputEl);

      const event = new KeyboardEvent('keydown', {key: 's'});
      Object.defineProperty(event, 'target', {value: inputEl, enumerable: true});

      document.dispatchEvent(event);

      // Input should not be focused by shortcut since we're already in an input
      expect(document.activeElement).not.toBe(input);
      document.body.removeChild(inputEl);
    });

    it('should not trigger shortcuts when modifier keys are pressed', () => {
      const event = new KeyboardEvent('keydown', {key: 's', ctrlKey: true});
      document.dispatchEvent(event);

      expect(document.activeElement).not.toBe(input);
    });

    it('should focus input when shortcut key is pressed', () => {
      // Click outside to blur any focused element
      document.body.focus();

      const event = new KeyboardEvent('keydown', {key: 's'});
      document.dispatchEvent(event);

      // Input should be focused
      expect(document.activeElement).toBe(input);
    });

    it('should clear and blur input when Escape is pressed', () => {
      input.value = 'test value';
      input.focus();

      const event = new KeyboardEvent('keydown', {key: 'Escape'});
      Object.defineProperty(event, 'target', {value: input, enumerable: true});
      input.dispatchEvent(event);

      expect(input.value).toBe('');
      expect(document.activeElement).not.toBe(input);
    });

    it('should handle case-insensitive key matching', () => {
      document.body.focus();

      const event = new KeyboardEvent('keydown', {key: 'S'});
      document.dispatchEvent(event);

      expect(document.activeElement).toBe(input);
    });
  });

  describe('kbd visibility toggle', () => {
    it('should hide kbd on input focus', () => {
      input.focus();

      expect(kbd.classList.contains('tw-hidden') || kbd.hasAttribute('hidden')).toBe(true);
    });

    it('should show kbd on input blur when input is empty', () => {
      input.focus();
      input.value = '';
      input.blur();

      // After blur, kbd should be visible if input is empty
      // The actual implementation uses toggleElem, so we check the visibility state
      expect(kbd.classList.contains('tw-hidden')).toBe(false);
    });

    it('should hide kbd on input blur when input has value', () => {
      input.value = 'test value';
      input.focus();
      input.blur();

      expect(kbd.classList.contains('tw-hidden')).toBe(true);
    });
  });

  describe('shortcut key validation', () => {
    it('should prevent default behavior when shortcut is triggered', () => {
      document.body.focus();

      const event = new KeyboardEvent('keydown', {key: 's'});
      const preventDefaultSpy = vi.spyOn(event, 'preventDefault');

      document.dispatchEvent(event);

      expect(preventDefaultSpy).toHaveBeenCalled();
    });

    it('should not trigger for non-registered keys', () => {
      document.body.focus();

      const event = new KeyboardEvent('keydown', {key: 'x'});
      document.dispatchEvent(event);

      expect(document.activeElement).not.toBe(input);
    });
  });

  describe('contenteditable handling', () => {
    it('should not trigger shortcuts when focus is in contenteditable', () => {
      const editable = document.createElement('div');
      editable.contentEditable = 'true';
      document.body.appendChild(editable);

      const event = new KeyboardEvent('keydown', {key: 's'});
      Object.defineProperty(event, 'target', {value: editable, enumerable: true});
      document.dispatchEvent(event);

      expect(document.activeElement).not.toBe(input);
      document.body.removeChild(editable);
    });
  });
});