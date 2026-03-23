import 'package:flutter/material.dart';
import 'package:lucide_icons/lucide_icons.dart';
import 'package:linker_app/core/constants/app_colors.dart';

class LinkerAvatar extends StatelessWidget {
  final String name;
  final double size;

  const LinkerAvatar({
    super.key,
    required this.name,
    this.size = 40,
  });

  Color _backgroundColor() {
    final colors = AppColors.avatarColors;
    final index = name.hashCode.abs() % colors.length;
    return colors[index];
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: _backgroundColor(),
        shape: BoxShape.circle,
      ),
      child: Center(
        child: Icon(
          LucideIcons.user,
          size: size * 0.45,
          color: AppColors.primary,
        ),
      ),
    );
  }
}
