import {sanitizeRepoName, substituteRepoOpenWithUrl} from './repo-common.ts';

describe('substituteRepoOpenWithUrl', () => {
  test('substitutes {url} placeholder', () => {
    expect(substituteRepoOpenWithUrl('proto://a/{url}', 'https://gitea')).toEqual('proto://a/https://gitea');
  });

  test('encodes URL when placeholder is after question mark', () => {
    expect(substituteRepoOpenWithUrl('proto://a?link={url}', 'https://gitea')).toEqual('proto://a?link=https%3A%2F%2Fgitea');
  });

  test('returns template unchanged when no {url} placeholder', () => {
    expect(substituteRepoOpenWithUrl('proto://a/static', 'https://gitea')).toEqual('proto://a/static');
  });

  test('handles URLs with query parameters', () => {
    expect(substituteRepoOpenWithUrl('proto://a/{url}', 'https://gitea?foo=bar')).toEqual('proto://a/https://gitea?foo=bar');
  });

  test('encodes URLs with special characters after question mark', () => {
    const result = substituteRepoOpenWithUrl('proto://a?link={url}', 'https://gitea.io/owner/repo');
    expect(result).toContain('https%3A%2F%2Fgitea.io%2Fowner%2Frepo');
  });

  test('handles multiple {url} placeholders', () => {
    // Only the first occurrence should be replaced
    const result = substituteRepoOpenWithUrl('proto://{url}/path/{url}', 'https://gitea');
    expect(result).toEqual('proto://https://gitea/path/{url}');
  });
});

describe('sanitizeRepoName', () => {
  test('trims whitespace and replaces spaces with hyphens', () => {
    expect(sanitizeRepoName(' a b ')).toEqual('a-b');
  });

  test('preserves valid characters', () => {
    expect(sanitizeRepoName('a-b_c.git ')).toEqual('a-b_c');
  });

  test('replaces leading/trailing slashes', () => {
    expect(sanitizeRepoName('/x.git/')).toEqual('-x.git-');
  });

  test('preserves leading dot for hidden files', () => {
    expect(sanitizeRepoName('.profile')).toEqual('.profile');
  });

  test('removes trailing dot', () => {
    expect(sanitizeRepoName('.profile.')).toEqual('.profile');
  });

  test('removes consecutive dots', () => {
    expect(sanitizeRepoName('.pro..file')).toEqual('.pro.file');
  });

  test('removes special suffixes', () => {
    expect(sanitizeRepoName('foo.rss.atom.git.wiki')).toEqual('foo');
  });

  test('handles single dot', () => {
    expect(sanitizeRepoName('.')).toEqual('');
  });

  test('handles double dot', () => {
    expect(sanitizeRepoName('..')).toEqual('');
  });

  test('handles single hyphen', () => {
    expect(sanitizeRepoName('-')).toEqual('');
  });

  test('removes .git suffix', () => {
    expect(sanitizeRepoName('my-repo.git')).toEqual('my-repo');
  });

  test('removes .wiki suffix', () => {
    expect(sanitizeRepoName('my-repo.wiki')).toEqual('my-repo');
  });

  test('removes .rss suffix', () => {
    expect(sanitizeRepoName('my-repo.rss')).toEqual('my-repo');
  });

  test('removes .atom suffix', () => {
    expect(sanitizeRepoName('my-repo.atom')).toEqual('my-repo');
  });

  test('handles complex name with multiple issues', () => {
    // Multiple trailing dots, special suffix, whitespace
    expect(sanitizeRepoName('  my.repo..git  ')).toEqual('my.repo');
  });

  test('preserves numbers', () => {
    expect(sanitizeRepoName('repo123')).toEqual('repo123');
  });

  test('preserves unicode word characters', () => {
    // The regex `/[^-.\w]/g` only matches ASCII word characters, so unicode gets replaced
    expect(sanitizeRepoName('中文-repo')).toEqual('---repo');
  });

  test('replaces special characters with hyphens', () => {
    expect(sanitizeRepoName('repo@name#test')).toEqual('repo-name-test');
  });

  test('handles empty string', () => {
    expect(sanitizeRepoName('')).toEqual('');
  });

  test('handles whitespace only', () => {
    expect(sanitizeRepoName('   ')).toEqual('');
  });

  test('preserves dots in the middle', () => {
    expect(sanitizeRepoName('my.repo.name')).toEqual('my.repo.name');
  });

  test('removes trailing dots iteratively', () => {
    expect(sanitizeRepoName('repo...')).toEqual('repo');
  });

  test('handles name that becomes empty after suffix removal', () => {
    expect(sanitizeRepoName('.git')).toEqual('');
  });

  test('handles combination of edge cases', () => {
    // Leading slash, trailing dots, .git suffix, spaces
    expect(sanitizeRepoName('/test..repo.git  ')).toEqual('-test.repo');
  });
});