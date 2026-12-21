import 'package:jomnay/core/error/result.dart';
import 'package:jomnay/features/auth/domain/entities/user.dart';

abstract interface class AuthRepository {
  // logs in and saves the token
  Future<Result<User>> login(String email, String password);

  // logged in  user, or err if there is no valid token
  Future<Result<User>> currentUser();

  // forgets the token
  Future<void> logout();
}
