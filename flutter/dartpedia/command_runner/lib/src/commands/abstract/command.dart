import 'dart:async';
import 'dart:collection';

import '../../../command_runner.dart';

abstract class Command extends Argument {
  final List<Option> _options = [];
  late CommandRunner runner;

  @override
  String get name;

  @override
  String? get help;

  @override
  Object? get defaultValue => null;

  @override
  String? get valueHelp => null;

  @override
  String get usage => '$name:  $description';

  String get description;

  bool get requiresArguments => false;

  UnmodifiableSetView<Option> get options => UnmodifiableSetView(_options.toSet());

  FutureOr<Object?> run(ArgResults args);

  void addFlag(
    String name,
    { String? help, String? abbr, String? valueHelp }
  ) {
    _options.add(
      Option(
        name,
        help: help,
        abbr: abbr,
        valueHelp: valueHelp,
        defaultValue: false,
        type: EOptionType.Flag,
      )
    );
  }

  void addOption(
    String name,
    { String? help, String? abbr, String? defaultValue, String? valueHelp }
  ) {
    _options.add(
      Option(
        name,
        help: help,
        abbr: abbr,
        defaultValue: defaultValue,
        valueHelp: valueHelp,
        type: EOptionType.Option,
      )
    );
  }
}
