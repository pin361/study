import 'package:birdly/logic/game.dart';
import 'package:flutter/material.dart';

class Tile extends StatelessWidget {
  const Tile(this.letter, this.hitType, { super.key });

  final String letter;
  final HitType hitType;

  @override
  Widget build(BuildContext ctx) {
    return Container(
      width: 60,
      height: 60,
      decoration: BoxDecoration(
        border: Border.all(color: Colors.grey.shade300),
        color: switch(hitType) {
          HitType.hit => Colors.green,
          HitType.partial => Colors.yellow,
          HitType.miss => Colors.grey,
          _ => Colors.white,
        }
      ),
      child: Center(child: Text(
        letter.toUpperCase(),
        style: Theme.of(ctx).textTheme.titleLarge,
      ),),
    );
  }
}