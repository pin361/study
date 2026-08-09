import 'package:flutter/material.dart';

import 'widgets/game_page.dart';

void main() {
  runApp(const MainApp());
}

class MainApp extends StatelessWidget {
  const MainApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      home: Scaffold(
        appBar: AppBar(
          title: Align(
            alignment: Alignment.center,
            child: Text('Birdle'),
          )
        ),
        body: Center(child: GamePage()),
      ),
    );
  }
}
