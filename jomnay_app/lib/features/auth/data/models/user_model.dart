import '../../domain/entities/user.dart';

class UserModel {
  const UserModel({
    required this.id,
    required this.name,
    required this.email,
    required this.defaultCurrency,
  });

  factory UserModel.fromJson(Map<String, dynamic> json) => UserModel(
    id: json['id'] as int,
    name: json['name'] as String,
    email: json['email'] as String,
    defaultCurrency: json['default_currency'] as String,
  );

  final int id;
  final String name;
  final String email;
  final String defaultCurrency;

  User toEntity() =>
      User(id: id, name: name, email: email, defaultCurrency: defaultCurrency);
}
