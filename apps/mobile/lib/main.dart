import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:linker_app/core/theme/app_theme.dart';
import 'package:linker_app/core/router/app_router.dart';

void main() {
  runApp(const ProviderScope(child: LinkerApp()));
}

class LinkerApp extends ConsumerWidget {
  const LinkerApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final router = ref.watch(routerProvider);

    return MaterialApp.router(
      title: 'Linker',
      theme: AppTheme.light,
      routerConfig: router,
      debugShowCheckedModeBanner: false,
    );
  }
}
