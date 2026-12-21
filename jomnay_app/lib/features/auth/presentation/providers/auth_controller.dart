import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../../core/error/failure.dart';
import '../../../../core/error/result.dart';
import '../../domain/entities/user.dart';
import '../../auth_providers.dart';

/// null = logged out. Loading = checking the saved token at startup.
class AuthController extends AsyncNotifier<User?> {
  @override
  Future<User?> build() async {
    final result = await ref.read(getCurrentUserProvider)();
    return switch (result) {
      Ok(:final value) => value,
      Err() => null, // no token, expired, or offline → login
    };
  }

  /// Returns null on success, or the Failure to show on the login screen.
  Future<Failure?> login(String email, String password) async {
    final result = await ref.read(loginProvider)(email, password);
    switch (result) {
      case Ok(:final value):
        state = AsyncData(value);
        return null;
      case Err(:final failure):
        return failure;
    }
  }

  Future<void> logout() async {
    await ref.read(logoutProvider)();
    state = const AsyncData(null);
  }
}

final authControllerProvider = AsyncNotifierProvider<AuthController, User?>(
  AuthController.new,
);
