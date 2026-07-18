import {copyToClipboard} from './clipboard.ts';

vi.mock('clippie', () => ({
  clippie: vi.fn(),
}));

import {clippie} from 'clippie';

describe('copyToClipboard', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test('returns true on successful copy', async () => {
    vi.mocked(clippie).mockResolvedValue(true);
    const result = await copyToClipboard('test content');
    expect(result).toBe(true);
    expect(clippie).toHaveBeenCalledWith('test content');
  });

  test('returns false on failed copy', async () => {
    vi.mocked(clippie).mockResolvedValue(false);
    const result = await copyToClipboard('test content');
    expect(result).toBe(false);
  });

  test('handles array content', async () => {
    vi.mocked(clippie).mockResolvedValue(true);
    const result = await copyToClipboard(['line1', 'line2']);
    expect(result).toBe(true);
    expect(clippie).toHaveBeenCalledWith(['line1', 'line2']);
  });

  test('handles Blob content', async () => {
    vi.mocked(clippie).mockResolvedValue(true);
    const blob = new Blob(['test'], {type: 'text/plain'});
    const result = await copyToClipboard(blob);
    expect(result).toBe(true);
    expect(clippie).toHaveBeenCalledWith(blob);
  });

  test('handles different content types', async () => {
    vi.mocked(clippie).mockResolvedValue(true);
    
    // String
    await copyToClipboard('text');
    expect(clippie).toHaveBeenCalledWith('text');
    
    // Array
    await copyToClipboard(['a', 'b']);
    expect(clippie).toHaveBeenCalledWith(['a', 'b']);
    
    // Blob
    const blob = new Blob(['data']);
    await copyToClipboard(blob);
    expect(clippie).toHaveBeenCalledWith(blob);
  });
});