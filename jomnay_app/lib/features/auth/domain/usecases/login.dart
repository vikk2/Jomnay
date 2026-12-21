import 'package:jomnay/core/error/result.dart';
import 'package:jomnay/features/auth/domain/entities/user.dart';
import 'package:jomnay/features/auth/domain/repositories/auth_repository.dart';

class Login {
  const Login(this._repo);

  final AuthRepository _repo;

  Future<Result<User>> call(String email, String password) =>
      _repo.login(email.trim().toLowerCase(), password);
}
