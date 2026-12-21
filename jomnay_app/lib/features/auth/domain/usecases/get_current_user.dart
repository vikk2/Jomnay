import 'package:jomnay/core/error/result.dart';
import 'package:jomnay/features/auth/domain/entities/user.dart';
import 'package:jomnay/features/auth/domain/repositories/auth_repository.dart';

class GetCurrentUser {
  const GetCurrentUser(this._repo);

  final AuthRepository _repo;

  Future<Result<User>> call() => _repo.currentUser();
}
