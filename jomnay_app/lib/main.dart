import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'app.dart';
import 'features/auth/presentation/providers/auth_controller.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // Check the saved token while Android's launch screen is still showing.
  final container = ProviderContainer();
  await container.read(authControllerProvider.future); // saved token → /auth/me

  runApp(UncontrolledProviderScope(container: container, child: const App()));
}
