import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest';

// Mock dependencies before import
vi.mock('./fetch.ts', () => ({
  GET: vi.fn().mockResolvedValue({
    ok: true,
    json: async () => [{title: 'Result'}],
  }),
}));

vi.mock('./errors.ts', () => ({
  errorName: vi.fn().mockReturnValue('AbortError'),
}));

vi.mock('../utils/url.ts', () => ({
  urlQueryEscape: (s: string) => encodeURIComponent(s),
}));

// Import after mocks
const {attachSearchBox} = await import('./search.ts');
const {GET} = await import('./fetch.ts');

describe('search', () => {
  let container: HTMLElement;
  let input: HTMLInputElement;
  let resultsEl: HTMLElement;

  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers();

    container = document.createElement('div');
    input = document.createElement('input');
    input.className = 'prompt';
    resultsEl = document.createElement('div');
    resultsEl.className = 'results';
    container.appendChild(input);
    container.appendChild(resultsEl);
    document.body.appendChild(container);
  });

  afterEach(() => {
    vi.useRealTimers();
    document.body.removeChild(container);
    vi.clearAllMocks();
  });

  describe('attachSearchBox', () => {
    it('should not attach if no input element exists', () => {
      const emptyContainer = document.createElement('div');
      document.body.appendChild(emptyContainer);

      const parse = vi.fn();
      attachSearchBox(emptyContainer, 'http://test.com/search?q={query}', parse);

      expect(parse).not.toHaveBeenCalled();
      document.body.removeChild(emptyContainer);
    });

    it('should create results container if it does not exist', () => {
      const containerNoResults = document.createElement('div');
      const inputEl = document.createElement('input');
      containerNoResults.appendChild(inputEl);
      document.body.appendChild(containerNoResults);

      const parse = vi.fn().mockReturnValue([]);
      attachSearchBox(containerNoResults, 'http://test.com/search?q={query}', parse);

      const results = containerNoResults.querySelector('.results');
      expect(results).toBeTruthy();
      document.body.removeChild(containerNoResults);
    });

    it('should hide results when query is shorter than minCharacters', async () => {
      vi.mocked(GET).mockResolvedValue({
        ok: true,
        json: async () => [],
      } as Response);

      const parse = vi.fn().mockReturnValue([]);
      attachSearchBox(container, 'http://test.com/search?q={query}', parse, {minCharacters: 3});

      input.value = 'ab';
      input.dispatchEvent(new Event('input'));

      await vi.runAllTimersAsync();

      expect(GET).not.toHaveBeenCalled();
    });

    it('should fetch results when query meets minCharacters', async () => {
      vi.mocked(GET).mockResolvedValue({
        ok: true,
        json: async () => [{title: 'Result 1'}],
      } as Response);

      const parse = vi.fn().mockImplementation((raw: any) => raw);
      attachSearchBox(container, 'http://test.com/search?q={query}', parse, {minCharacters: 2});

      input.value = 'test';
      input.dispatchEvent(new Event('input'));

      await vi.runAllTimersAsync();

      expect(GET).toHaveBeenCalledWith('http://test.com/search?q=test', expect.any(Object));
    });

    it('should handle HTTP errors gracefully', async () => {
      vi.mocked(GET).mockResolvedValue({
        ok: false,
        status: 500,
      } as Response);

      const parse = vi.fn();
      attachSearchBox(container, 'http://test.com/search?q={query}', parse);

      input.value = 'test';
      input.dispatchEvent(new Event('input'));

      await vi.runAllTimersAsync();

      expect(parse).not.toHaveBeenCalled();
    });
  });
});