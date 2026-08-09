import 'search-result.dart';

class SearchResults {
  final List<SearchResult> results;
  final String? searchTerm;

  SearchResults(this.results, { this.searchTerm });

  @override
  String toString() {
    final StringBuffer pretty = StringBuffer();
    for (final SearchResult result in results) {
      pretty.write('${result.url} \n');
    }
    return '\nSearchResults for $searchTerm: \n$pretty';
  }

  static SearchResults fromJson(List<Object?> json) {
    final List<SearchResult> results = <SearchResult>[];

    if (json case [
      String searchTerm,
      Iterable articleTitles,
      Iterable _,
      Iterable urls,
    ]) {
      final List titlesList = articleTitles.toList();
      final List urlList = urls.toList();

      for (int i = 0; i < articleTitles.length; i++) {
        results.add(SearchResult(title: titlesList[i], url: urlList[i]));
      }

      return SearchResults(results, searchTerm: searchTerm);
    }

    throw FormatException('Could not deserialize SearchResults, json=$json');
  }
}
