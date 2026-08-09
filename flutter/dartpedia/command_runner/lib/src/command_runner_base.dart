import 'dart:async';
import 'dart:collection';
import 'dart:io';

import 'commands/base/arg-results.dart';
import 'commands/base/arguments.const.dart';
import 'commands/abstract/command.dart';
import 'helpers/exceptions/argument-exception.dart';
import 'commands/base/option.dart';

class CommandRunner {
  final Map<String, Command> _commands = <String, Command>{};

  UnmodifiableSetView<Command> get commands => UnmodifiableSetView({ ..._commands.values });

  String get usage {
    final exeFile = Platform.script.path.split('/').last;

    return 'Usage: dart bin/$exeFile <command> [commandArg?] [...options?]';
  }

  Future<void> run(List<String> input) async {
    try {
      final ArgResults results = parse(input);

      if(results.command != null) {
        Object? output = await results.command!.run(results);
        if (onOutput != null) {
          await onOutput!(output.toString());
        } else {
          print(output.toString());
        }
      }
    } on Exception catch(exception) {
      if(onError != null) {
        onError!(exception);
      } else {
        rethrow;
      }
    }
  }

  FutureOr<void> Function(String)? onOutput;

  FutureOr<void> Function(Object)? onError;

  CommandRunner({ this.onOutput, this.onError });

  void addCommand(Command cmd) {
    _commands[cmd.name] = cmd;

    cmd.runner = this;
  }

  // [Step 6 update] This method is replaced entirely.
  ArgResults parse(List<String> input) {
    ArgResults results = ArgResults();
    if (input.isEmpty) return results;

    // Throw an exception if the command is not recognized.
    if (_commands.containsKey(input.first)) {
      results.command = _commands[input.first];
      input = input.sublist(1);
    } else {
      throw ArgumentException(
        'The first word of input must be a command.',
        null,
        input.first,
      );
    }

    // Throw an exception if multiple commands are provided.
    if (results.command != null &&
        input.isNotEmpty &&
        _commands.containsKey(input.first)) {
      throw ArgumentException(
        'Input can only contain one command. Got ${input.first} and ${results.command!.name}',
        null,
        input.first,
      );
    }

    // Section: Handle options, including flags.
    Map<Option, Object?> inputOptions = {};
    int i = 0;
    while (i < input.length) {
      if (input[i].startsWith('-')) {
        var base1 = _removeDash(input[i]);
        // Throw an exception if an option is not recognized for the given command.
        var option = results.command!.options.firstWhere(
          (option) => option.name == base1 || option.abbr == base1,
          orElse: () {
            throw ArgumentException(
              'Unknown option ${input[i]}',
              results.command!.name,
              input[i],
            );
          },
        );

        if (option.type == EOptionType.Flag) {
          inputOptions[option] = true;
          i++;
          continue;
        }

        if (option.type == EOptionType.Option) {
          // Throw an exception if an option requires an argument but none is given.
          if (i + 1 >= input.length) {
            throw ArgumentException(
              'Option ${option.name} requires an argument',
              results.command!.name,
              option.name,
            );
          }
          if (input[i + 1].startsWith('-')) {
            throw ArgumentException(
              'Option ${option.name} requires an argument, but got another option ${input[i + 1]}',
              results.command!.name,
              option.name,
            );
          }
          var arg = input[i + 1];
          inputOptions[option] = arg;
          i++;
        }
      } else {
        // Throw an exception if more than one positional argument is provided.
        if (results.commandArg != null && results.commandArg!.isNotEmpty) {
          throw ArgumentException(
            'Commands can only have up to one argument.',
            results.command!.name,
            input[i],
          );
        }
        results.commandArg = input[i];
      }
      i++;
    }
    results.options = inputOptions;

    return results;
  }

  String _removeDash(String input) {
    if (input.startsWith('--')) {
      return input.substring(2);
    }
    if (input.startsWith('-')) {
      return input.substring(1);
    }
    return input;
  }
}
