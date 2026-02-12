import { t } from './tester';
import { parseTokens } from './parseTokens';

t('t1')
  .expect(parseTokens('test text'))
  .toDeepEqual(
    [ { tokenType: 'text', instance: { text: 'test text' } } ]
  );

t('t2')
  .expect(parseTokens('test text1 [some link1](url1)'))
  .toDeepEqual(
    [
      { tokenType: 'text', instance: { text: 'test text1 ' } },
      {
        tokenType: 'link',
        instance: { name: '[some link1]', url: '(url1)' }
      }
    ]
  );

t('t3').expect(parseTokens('test text1 [some link1](url1) text text at the end.')).toDeepEqual(
[
  { tokenType: 'text', instance: { text: 'test text1 ' } },
  {
    tokenType: 'link',
    instance: { name: '[some link1]', url: '(url1)' }
  },
  { tokenType: 'text', instance: { text: ' text text at the end.' } }
]
);

t('t4').expect(parseTokens('[some link1](url1)[some link2](url2)')).toDeepEqual([
  {
    tokenType: 'link',
    instance: { name: '[some link1]', url: '(url1)' }
  },
  {
    tokenType: 'link',
    instance: { name: '[some link2]', url: '(url2)' }
  }
])

t('t5').expect(parseTokens('text as begin [some link1](url1)text before links [some link2](url2) text after all')).toDeepEqual([
  { tokenType: 'text', instance: { text: 'text as begin ' } },
  {
    tokenType: 'link',
    instance: { name: '[some link1]', url: '(url1)' }
  },
  { tokenType: 'text', instance: { text: 'text before links ' } },
  {
    tokenType: 'link',
    instance: { name: '[some link2]', url: '(url2)' }
  },
  { tokenType: 'text', instance: { text: ' text after all' } }
]);

// Multiline
t('t6').expect(parseTokens('test\r\n\ntext1 [some link1](url1)')).toDeepEqual([
  { tokenType: 'text', instance: { text: 'test\r\n\ntext1 ' } },
  {
    tokenType: 'link',
    instance: { name: '[some link1]', url: '(url1)' }
  }
]);