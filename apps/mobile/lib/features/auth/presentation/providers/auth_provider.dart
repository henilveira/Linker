import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:linker_app/core/constants/app_constants.dart';

class AuthState {
  final bool isAuthenticated;
  final bool hasCompletedOnboarding;
  final bool hasProfile;
  final bool hasBracelet;
  final String userId;

  const AuthState({
    this.isAuthenticated = false,
    this.hasCompletedOnboarding = false,
    this.hasProfile = false,
    this.hasBracelet = false,
    this.userId = '',
  });

  AuthState copyWith({
    bool? isAuthenticated,
    bool? hasCompletedOnboarding,
    bool? hasProfile,
    bool? hasBracelet,
    String? userId,
  }) {
    return AuthState(
      isAuthenticated: isAuthenticated ?? this.isAuthenticated,
      hasCompletedOnboarding:
          hasCompletedOnboarding ?? this.hasCompletedOnboarding,
      hasProfile: hasProfile ?? this.hasProfile,
      hasBracelet: hasBracelet ?? this.hasBracelet,
      userId: userId ?? this.userId,
    );
  }
}

class AuthNotifier extends StateNotifier<AuthState> {
  AuthNotifier() : super(const AuthState()) {
    _loadPersistedState();
  }

  Future<void> _loadPersistedState() async {
    final prefs = await SharedPreferences.getInstance();
    final onboardingComplete =
        prefs.getBool(AppConstants.onboardingCompleteKey) ?? false;
    state = state.copyWith(hasCompletedOnboarding: onboardingComplete);
  }

  Future<void> completeOnboarding() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool(AppConstants.onboardingCompleteKey, true);
    state = state.copyWith(hasCompletedOnboarding: true);
  }

  Future<void> login(String provider) async {
    // In a real implementation, this would call the appropriate auth provider.
    // For now, simulate a successful login.
    state = state.copyWith(
      isAuthenticated: true,
      userId: 'user_${DateTime.now().millisecondsSinceEpoch}',
    );
  }

  void createProfile() {
    state = state.copyWith(hasProfile: true);
  }

  void linkBracelet() {
    state = state.copyWith(hasBracelet: true);
  }

  Future<void> logout() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(AppConstants.accessTokenKey);
    await prefs.remove(AppConstants.refreshTokenKey);
    await prefs.remove(AppConstants.userIdKey);
    state = const AuthState(hasCompletedOnboarding: true);
  }
}

final authStateProvider =
    StateNotifierProvider<AuthNotifier, AuthState>((ref) {
  return AuthNotifier();
});
