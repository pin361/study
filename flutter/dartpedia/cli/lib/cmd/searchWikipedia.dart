import 'dart:io';

import '../cli.dart';

void searchWikipedia(List<String>? args) async {
  final String articleTitle;

  // print('searchWikipedia received arguments: $args');
  if(args == null || args.isEmpty) {
    print('Please provide an article title.');

    articleTitle = stdin.readLineSync() ?? '';
  } else {
    articleTitle = args.join(' ');
  }

  if(articleTitle.isEmpty) {
    print('No article title provided => return.');

    return;
  }

  print('Looking up articles about "$articleTitle". Please wait..');

  print(await getWikipediaArticle(articleTitle));
}
