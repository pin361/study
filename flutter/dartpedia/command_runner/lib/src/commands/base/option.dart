
import '../abstract/index.dart';
import 'arguments.const.dart';

class Option extends Argument {
  Option(
    this.name,
    {
      required this.type,
      this.help,
      this.abbr,
      this.defaultValue,
      this.valueHelp,
    }
  );

  @override
  final String name;

  @override
  final String? help;

  @override
  final Object? defaultValue;

  @override
  final String? valueHelp;

  final EOptionType type;

  final String? abbr;

  @override
  String get usage {
    if(abbr != null) {
      return '-$abbr,--$name: $help';
    }

    return '--$name: $help';
  }
}
