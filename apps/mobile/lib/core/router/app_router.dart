import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../features/auth/presentation/providers/auth_provider.dart';
import '../../features/onboarding/presentation/screens/onboarding_screen.dart';
import '../../features/auth/presentation/screens/login_screen.dart';
import '../../features/profile/presentation/screens/create_profile_screen.dart';
import '../../features/bracelet/presentation/screens/bracelet_pairing_screen.dart';
import '../../features/scan/presentation/screens/scan_screen.dart';
import '../../features/connections/presentation/screens/connection_detail_screen.dart';
import 'shell_screen.dart';

final routerProvider = Provider<GoRouter>((ref) {
  final authState = ref.watch(authStateProvider);

  return GoRouter(
    initialLocation: '/',
    redirect: (context, state) {
      final isLoggedIn = authState.isAuthenticated;
      final hasCompletedOnboarding = authState.hasCompletedOnboarding;
      final path = state.matchedLocation;

      if (!hasCompletedOnboarding) {
        if (path != '/onboarding') return '/onboarding';
        return null;
      }

      if (!isLoggedIn) {
        if (path != '/login') return '/login';
        return null;
      }

      if (!authState.hasProfile) {
        if (path != '/create-profile') return '/create-profile';
        return null;
      }

      if (!authState.hasBracelet) {
        if (path != '/pair-bracelet') return '/pair-bracelet';
        return null;
      }

      if (path == '/onboarding' || path == '/login' ||
          path == '/create-profile' || path == '/pair-bracelet') {
        return '/';
      }

      return null;
    },
    routes: [
      GoRoute(
        path: '/onboarding',
        builder: (context, state) => const OnboardingScreen(),
      ),
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: '/create-profile',
        builder: (context, state) => const CreateProfileScreen(),
      ),
      GoRoute(
        path: '/pair-bracelet',
        builder: (context, state) => const BraceletPairingScreen(),
      ),
      ShellRoute(
        builder: (context, state, child) => ShellScreen(child: child),
        routes: [
          GoRoute(
            path: '/',
            pageBuilder: (context, state) => const NoTransitionPage(
              child: _HomePlaceholder(),
            ),
          ),
          GoRoute(
            path: '/connections',
            pageBuilder: (context, state) => const NoTransitionPage(
              child: _ConnectionsPlaceholder(),
            ),
            routes: [
              GoRoute(
                path: ':id',
                builder: (context, state) {
                  final id = state.pathParameters['id']!;
                  return ConnectionDetailScreen(connectionId: id);
                },
              ),
            ],
          ),
          GoRoute(
            path: '/events',
            pageBuilder: (context, state) => const NoTransitionPage(
              child: _EventsPlaceholder(),
            ),
          ),
          GoRoute(
            path: '/profile',
            pageBuilder: (context, state) => const NoTransitionPage(
              child: _ProfilePlaceholder(),
            ),
          ),
        ],
      ),
      GoRoute(
        path: '/scan',
        builder: (context, state) => const ScanScreen(),
      ),
    ],
  );
});

// These will be replaced by actual screens — imported via the shell
class _HomePlaceholder extends StatelessWidget {
  const _HomePlaceholder();
  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}

class _ConnectionsPlaceholder extends StatelessWidget {
  const _ConnectionsPlaceholder();
  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}

class _EventsPlaceholder extends StatelessWidget {
  const _EventsPlaceholder();
  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}

class _ProfilePlaceholder extends StatelessWidget {
  const _ProfilePlaceholder();
  @override
  Widget build(BuildContext context) => const SizedBox.shrink();
}
