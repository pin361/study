import 'package:flutter/material.dart';

import '../logic/game.dart';
import 'guess_input.dart';
import 'tile.dart';

class GamePage extends StatelessWidget {
  GamePage({super.key});
  // This manages game logic, and is out of scope for this lesson.
  final Game _game = Game();

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(8.0),
      child: Column(
        spacing: 5.0,
        children: [
          for (var guess in _game.guesses)
            Row(
              spacing: 5.0,
              children: [
                for (var word in guess)
                  Tile(word.char, word.type)
              ],
            ),
          GuessInput(onSubmitGuess: (String input) {
            print(input);
          }),
        ],
      ),
    );
  }
}
