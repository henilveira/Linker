import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:lucide_icons/lucide_icons.dart';
import 'package:linker_app/core/constants/app_colors.dart';
import 'package:linker_app/shared/widgets/linker_text_field.dart';
import 'package:linker_app/features/auth/presentation/providers/auth_provider.dart';

class CreateProfileScreen extends ConsumerStatefulWidget {
  const CreateProfileScreen({super.key});

  @override
  ConsumerState<CreateProfileScreen> createState() =>
      _CreateProfileScreenState();
}

class _CreateProfileScreenState extends ConsumerState<CreateProfileScreen> {
  final _nomeController = TextEditingController();
  final _emailController = TextEditingController();
  final _githubController = TextEditingController();
  final _linkedinController = TextEditingController();
  final _whatsappController = TextEditingController();
  final _cargoController = TextEditingController();
  final _empresaController = TextEditingController();
  final _siteController = TextEditingController();

  @override
  void dispose() {
    _nomeController.dispose();
    _emailController.dispose();
    _githubController.dispose();
    _linkedinController.dispose();
    _whatsappController.dispose();
    _cargoController.dispose();
    _empresaController.dispose();
    _siteController.dispose();
    super.dispose();
  }

  void _onSave() {
    ref.read(authStateProvider.notifier).createProfile();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.background,
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const SizedBox(height: 8),
              const Text(
                'Criar Perfil',
                style: TextStyle(
                  fontFamily: 'Inter',
                  fontSize: 24,
                  fontWeight: FontWeight.w700,
                  color: AppColors.textPrimary,
                ),
              ),
              const SizedBox(height: 4),
              const Text(
                'Preencha suas informações para começar',
                style: TextStyle(
                  fontFamily: 'Inter',
                  fontSize: 15,
                  fontWeight: FontWeight.w400,
                  color: AppColors.textSecondary,
                ),
              ),
              const SizedBox(height: 32),

              // Avatar area
              Center(
                child: Stack(
                  children: [
                    Container(
                      width: 96,
                      height: 96,
                      decoration: const BoxDecoration(
                        color: AppColors.primaryBgLight,
                        shape: BoxShape.circle,
                      ),
                      child: const Center(
                        child: Icon(
                          LucideIcons.camera,
                          size: 32,
                          color: AppColors.primary,
                        ),
                      ),
                    ),
                    Positioned(
                      bottom: 0,
                      right: 0,
                      child: Container(
                        width: 32,
                        height: 32,
                        decoration: BoxDecoration(
                          color: AppColors.primary,
                          shape: BoxShape.circle,
                          border: Border.all(
                            color: AppColors.background,
                            width: 2,
                          ),
                        ),
                        child: const Icon(
                          LucideIcons.plus,
                          size: 16,
                          color: Colors.white,
                        ),
                      ),
                    ),
                  ],
                ),
              ),

              const SizedBox(height: 32),

              // Nome completo
              LinkerTextField(
                label: 'Nome completo',
                hint: 'Seu nome completo',
                controller: _nomeController,
                prefixIcon: LucideIcons.user,
              ),
              const SizedBox(height: 20),

              // E-mail (read-only)
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'E-mail',
                    style: TextStyle(
                      fontFamily: 'Inter',
                      fontSize: 13,
                      fontWeight: FontWeight.w500,
                      color: AppColors.textSecondary,
                    ),
                  ),
                  const SizedBox(height: 6),
                  TextField(
                    controller: _emailController,
                    readOnly: true,
                    style: const TextStyle(
                      fontFamily: 'Inter',
                      fontSize: 15,
                      fontWeight: FontWeight.w400,
                      color: AppColors.textTertiary,
                    ),
                    decoration: InputDecoration(
                      hintText: 'Preenchido pelo provedor',
                      hintStyle: const TextStyle(
                        fontFamily: 'Inter',
                        fontSize: 15,
                        color: AppColors.textTertiary,
                      ),
                      prefixIcon: const Icon(
                        LucideIcons.mail,
                        size: 18,
                        color: AppColors.textTertiary,
                      ),
                      filled: true,
                      fillColor: AppColors.surface,
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: 14,
                        vertical: 12,
                      ),
                      enabledBorder: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(10),
                        borderSide: const BorderSide(
                          color: AppColors.border,
                          width: 1.5,
                        ),
                      ),
                      focusedBorder: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(10),
                        borderSide: const BorderSide(
                          color: AppColors.border,
                          width: 1.5,
                        ),
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 20),

              // GitHub
              LinkerTextField(
                label: 'GitHub',
                hint: '@seu-usuario',
                controller: _githubController,
                prefixIcon: LucideIcons.github,
              ),
              const SizedBox(height: 20),

              // LinkedIn
              LinkerTextField(
                label: 'LinkedIn',
                hint: 'https://linkedin.com/in/seu-perfil',
                controller: _linkedinController,
                prefixIcon: LucideIcons.linkedin,
              ),
              const SizedBox(height: 20),

              // WhatsApp
              LinkerTextField(
                label: 'WhatsApp',
                hint: '(00) 00000-0000',
                controller: _whatsappController,
                prefixIcon: LucideIcons.phone,
              ),
              const SizedBox(height: 20),

              // Cargo
              LinkerTextField(
                label: 'Cargo',
                hint: 'Ex: Desenvolvedor Full Stack',
                controller: _cargoController,
                prefixIcon: LucideIcons.briefcase,
              ),
              const SizedBox(height: 20),

              // Empresa
              LinkerTextField(
                label: 'Empresa',
                hint: 'Onde você trabalha',
                controller: _empresaController,
                prefixIcon: LucideIcons.building2,
              ),
              const SizedBox(height: 20),

              // URL do Site
              LinkerTextField(
                label: 'URL do Site',
                hint: 'https://seu-site.com',
                controller: _siteController,
                prefixIcon: LucideIcons.globe,
              ),
              const SizedBox(height: 32),

              // Save button
              SizedBox(
                width: double.infinity,
                height: 52,
                child: ElevatedButton(
                  onPressed: _onSave,
                  style: ElevatedButton.styleFrom(
                    backgroundColor: AppColors.primary,
                    foregroundColor: Colors.white,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                    ),
                    elevation: 0,
                  ),
                  child: const Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Text(
                        'Salvar Perfil',
                        style: TextStyle(
                          fontFamily: 'Inter',
                          fontSize: 15,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      SizedBox(width: 8),
                      Icon(LucideIcons.arrowRight, size: 18),
                    ],
                  ),
                ),
              ),
              const SizedBox(height: 24),
            ],
          ),
        ),
      ),
    );
  }
}
