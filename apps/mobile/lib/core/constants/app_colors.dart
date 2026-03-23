import 'dart:ui';

abstract final class AppColors {
  // Primary
  static const primary = Color(0xFF1D4ED8);
  static const primaryLight = Color(0xFF3B82F6);
  static const primaryBg = Color(0xFFEFF6FF);
  static const primaryBgLight = Color(0xFFDBEAFE);

  // Neutrals
  static const textPrimary = Color(0xFF18181B);
  static const textSecondary = Color(0xFF71717A);
  static const textTertiary = Color(0xFFA1A1AA);
  static const textMuted = Color(0xFFD4D4D8);

  // Backgrounds
  static const background = Color(0xFFFFFFFF);
  static const surface = Color(0xFFF4F4F5);
  static const border = Color(0xFFE4E4E7);

  // Semantic
  static const success = Color(0xFF4ADE80);
  static const successBg = Color(0xFFDCFCE7);
  static const successText = Color(0xFF16A34A);
  static const error = Color(0xFFEF4444);
  static const errorBg = Color(0xFFFEE2E2);
  static const warning = Color(0xFFF59E0B);
  static const warningBg = Color(0xFFFEF3C7);
  static const info = Color(0xFF3B82F6);
  static const infoBg = Color(0xFFDBEAFE);

  // Avatar palette
  static const avatarColors = [
    Color(0xFFDBEAFE), // blue
    Color(0xFFDCFCE7), // green
    Color(0xFFFEF3C7), // yellow
    Color(0xFFEDE9FE), // purple
    Color(0xFFFFE4E6), // pink
    Color(0xFFCCFBF1), // teal
    Color(0xFFFFF7ED), // orange
  ];
}
