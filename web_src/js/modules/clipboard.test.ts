import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';

// Mock all dependencies before importing the module
vi.mock('clippie', () => ({
  clippie: vi.fn().mockResolvedValue(true),
}));

vi.mock('../utils.ts', () => ({
  sleep: vi.fn().mockResolvedValue(undefined),
}));

vi.mock('../svg.ts', () => ({
  svg: vi.fn().mockReturnValue('<svg></svg>'),
}));

vi.mock('../utils/dom.ts', () => ({
  createElementFromHTML: vi.fn().mockReturnValue(document.createElementNS('http://www.w3.org/2000/svg', 'svg')),
}));

vi.mock('./tippy.ts', () => ({
  showTemporaryTooltip: vi.fn(),
}));

// Import after mocks are set up
const {copyToClipboard, copyToClipboardWithFeedback, initGlobalCopyToClipboardListener} = await import('./clipboard.ts');
const {clippie} = await import('clippie');

describe('clipboard', () => {
  const mockClippie = vi.mocked(clippie);

  beforeEach(() => {
    vi.clearAllMocks();
    window.config = {
      i18n: {
        copy_success: 'Copied!',
        copy_error: 'Copy failed',
      },
    } as any;
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  describe('copyToClipboard', () => {
    it('should call clippie with the provided content', async () => {
      mockClippie.mockResolvedValueOnce(true);
      const result = await copyToClipboard('test content');
      expect(mockClippie).toHaveBeenCalledWith('test content');
      expect(result).toBe(true);
    });

    it('should return false when clippie fails', async () => {
      mockClippie.mockResolvedValueOnce(false);
      const result = await copyToClipboard('test content');
      expect(result).toBe(false);
    });
  });

  describe('copyToClipboardWithFeedback', () => {
    it('should prevent duplicate copy actions on the same target', async () => {
      mockClippie.mockResolvedValue(true);
      const target = document.createElement('button');
      target.innerHTML = '<svg class="octicon-copy" width="16"></svg>';

      const promise1 = copyToClipboardWithFeedback(target, 'content');
      const promise2 = copyToClipboardWithFeedback(target, 'content2');

      await Promise.all([promise1, promise2]);
      expect(mockClippie).toHaveBeenCalledTimes(1);
    });

    it('should handle errors gracefully', async () => {
      mockClippie.mockRejectedValue(new Error('Clipboard error'));
      const consoleErrorSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
      const target = document.createElement('button');

      await copyToClipboardWithFeedback(target, 'content');
      expect(consoleErrorSpy).toHaveBeenCalled();
      consoleErrorSpy.mockRestore();
    });
  });

  describe('initGlobalCopyToClipboardListener', () => {
    it('should handle data-clipboard-text attribute', async () => {
      mockClippie.mockResolvedValue(true);

      initGlobalCopyToClipboardListener();

      const button = document.createElement('button');
      button.setAttribute('data-clipboard-text', 'test text');
      document.body.appendChild(button);
      button.click();

      await new Promise(resolve => setTimeout(resolve, 50));

      expect(mockClippie).toHaveBeenCalled();
      document.body.removeChild(button);
    });
  });
});